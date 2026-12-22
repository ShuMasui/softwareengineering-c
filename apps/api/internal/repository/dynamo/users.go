package dynamo

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/domain"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/repository"
)

type userItem struct {
	keys
	Email string `dynamodbav:"email"`
}

type studentItem struct {
	keys
	StudentCd   string `dynamodbav:"student_cd"`
	StudentName string `dynamodbav:"student_name"`
}

type teacherItem struct {
	keys
	TeacherName string `dynamodbav:"teacher_name"`
}

type cardItem struct {
	keys
	ValidFlg        int    `dynamodbav:"valid_flg"`
	InvalidDatetime string `dynamodbav:"invalid_datetime,omitempty"`
}

type cardLockItem struct {
	keys
	StudentID string `dynamodbav:"student_id"`
}

// GetUser は User と Student または Teacher から本人を作る（アクセスパターン #11）。
func (st *Store) GetUser(ctx context.Context, id string) (domain.User, error) {
	var u userItem
	if ok, err := st.get(ctx, userPK(id), metaSK, &u); err != nil || !ok {
		return domain.User{}, notFound(err, ok)
	}
	var stu studentItem
	if ok, err := st.get(ctx, studentPK(id), metaSK, &stu); err != nil {
		return domain.User{}, err
	} else if ok {
		return domain.User{ID: id, Name: stu.StudentName, Email: u.Email, Role: domain.RoleStudent}, nil
	}
	var t teacherItem
	if ok, err := st.get(ctx, teacherPK(id), metaSK, &t); err != nil || !ok {
		return domain.User{}, notFound(err, ok)
	}
	return domain.User{ID: id, Name: t.TeacherName, Email: u.Email, Role: domain.RoleTeacher}, nil
}

func notFound(err error, ok bool) error {
	if err != nil {
		return err
	}
	return repository.ErrNotFound
}

// PutTeacher は教員を作る。最初の教員は初期データとして投入する（設計書11章 #3）。
func (st *Store) PutTeacher(ctx context.Context, id, name, email string) error {
	_, err := st.db.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{TransactItems: []types.TransactWriteItem{
		{Put: &types.Put{TableName: &st.table, Item: marshal(userItem{keys{PK: userPK(id), SK: metaSK}, email})}},
		{Put: &types.Put{TableName: &st.table, Item: marshal(teacherItem{keys{PK: teacherPK(id), SK: metaSK}, name})}},
	}})
	return err
}

func (st *Store) CreateStudent(ctx context.Context, x domain.Student) error {
	_, err := st.db.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{TransactItems: []types.TransactWriteItem{
		{Put: &types.Put{TableName: &st.table, ConditionExpression: aws.String("attribute_not_exists(PK)"),
			Item: marshal(cardLockItem{keys{PK: cdLockPK(x.Cd), SK: lockSK}, x.ID})}},
		{Put: &types.Put{TableName: &st.table, ConditionExpression: aws.String("attribute_not_exists(PK)"),
			Item: marshal(userItem{keys{PK: userPK(x.ID), SK: metaSK}, x.Email})}},
		{Put: &types.Put{TableName: &st.table, ConditionExpression: aws.String("attribute_not_exists(PK)"),
			Item: marshal(studentItem{keys{PK: studentPK(x.ID), SK: metaSK, GSI1PK: "ALL_STUDENT", GSI1SK: x.Cd}, x.Cd, x.Name})}},
	}})
	if conditionFailed(err) {
		return repository.ErrDuplicateStudent
	}
	return err
}

func (st *Store) GetStudent(ctx context.Context, id string) (domain.Student, error) {
	var stu studentItem
	if ok, err := st.get(ctx, studentPK(id), metaSK, &stu); err != nil || !ok {
		return domain.Student{}, notFound(err, ok)
	}
	var u userItem
	if _, err := st.get(ctx, userPK(id), metaSK, &u); err != nil {
		return domain.Student{}, err
	}
	has, err := st.hasValidCard(ctx, id)
	if err != nil {
		return domain.Student{}, err
	}
	return domain.Student{ID: id, Cd: stu.StudentCd, Name: stu.StudentName, Email: u.Email, CardRegistered: has}, nil
}

// FindStudentByCd は学籍番号のロック項目から学生IDを引く。
func (st *Store) FindStudentByCd(ctx context.Context, cd string) (domain.Student, error) {
	var l cardLockItem
	if ok, err := st.get(ctx, cdLockPK(cd), lockSK, &l); err != nil || !ok {
		return domain.Student{}, notFound(err, ok)
	}
	return st.GetStudent(ctx, l.StudentID)
}

func (st *Store) UpdateStudent(ctx context.Context, id, name, email string) (domain.Student, error) {
	exists := aws.String("attribute_exists(PK)")
	_, err := st.db.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{TransactItems: []types.TransactWriteItem{
		{Update: &types.Update{TableName: &st.table, Key: key(userPK(id), metaSK), ConditionExpression: exists,
			UpdateExpression:          aws.String("SET email = :e"),
			ExpressionAttributeValues: map[string]types.AttributeValue{":e": s(email)}}},
		{Update: &types.Update{TableName: &st.table, Key: key(studentPK(id), metaSK), ConditionExpression: exists,
			UpdateExpression:          aws.String("SET student_name = :n"),
			ExpressionAttributeValues: map[string]types.AttributeValue{":n": s(name)}}},
	}})
	if conditionFailed(err) {
		return domain.Student{}, repository.ErrNotFound
	}
	if err != nil {
		return domain.Student{}, err
	}
	return st.GetStudent(ctx, id)
}

func (st *Store) ListStudents(ctx context.Context, onlyNoCard bool) ([]domain.Student, error) {
	var items []studentItem
	err := st.query(ctx, &dynamodb.QueryInput{
		IndexName:                 aws.String("GSI1"),
		KeyConditionExpression:    aws.String("GSI1PK = :p"),
		ExpressionAttributeValues: map[string]types.AttributeValue{":p": s("ALL_STUDENT")},
	}, &items)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Student, 0, len(items))
	for _, it := range items {
		id := it.PK[len("STUDENT#"):]
		stu, err := st.GetStudent(ctx, id)
		if err != nil {
			return nil, err
		}
		if onlyNoCard && stu.CardRegistered {
			continue
		}
		out = append(out, stu)
	}
	return out, nil
}

// validCards は学生の有効な学生証（card_uid）を返す。
func (st *Store) validCards(ctx context.Context, studentID string) ([]string, error) {
	var items []cardItem
	err := st.query(ctx, &dynamodb.QueryInput{
		KeyConditionExpression:    aws.String("PK = :p AND begins_with(SK, :c)"),
		FilterExpression:          aws.String("valid_flg = :v"),
		ExpressionAttributeValues: map[string]types.AttributeValue{":p": s(studentPK(studentID)), ":c": s("CARD#"), ":v": n(1)},
		ConsistentRead:            aws.Bool(true),
	}, &items)
	if err != nil {
		return nil, err
	}
	uids := make([]string, len(items))
	for i, it := range items {
		uids[i] = it.SK[len("CARD#"):]
	}
	return uids, nil
}

func (st *Store) hasValidCard(ctx context.Context, studentID string) (bool, error) {
	uids, err := st.validCards(ctx, studentID)
	return len(uids) > 0, err
}

func (st *Store) RegisterCard(ctx context.Context, studentID, cardUID string) error {
	_, err := st.db.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{TransactItems: []types.TransactWriteItem{
		{Put: &types.Put{TableName: &st.table, ConditionExpression: aws.String("attribute_not_exists(PK)"),
			Item: marshal(cardLockItem{keys{PK: cardLockPK(cardUID), SK: validSK}, studentID})}},
		{Put: &types.Put{TableName: &st.table,
			Item: marshal(cardItem{keys: keys{PK: studentPK(studentID), SK: "CARD#" + cardUID}, ValidFlg: 1})}},
	}})
	if !conditionFailed(err) {
		return err
	}
	// すでに有効な登録がある。同じ学生なら登録済みとして成功、別の学生なら重複。
	var l cardLockItem
	if ok, gerr := st.get(ctx, cardLockPK(cardUID), validSK, &l); gerr != nil {
		return gerr
	} else if ok && l.StudentID == studentID {
		return nil
	}
	return repository.ErrCardTaken
}

func (st *Store) InvalidateCards(ctx context.Context, studentID string, at time.Time) error {
	uids, err := st.validCards(ctx, studentID)
	if err != nil {
		return err
	}
	if len(uids) == 0 {
		return repository.ErrNotFound
	}
	for _, uid := range uids {
		_, err := st.db.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{TransactItems: []types.TransactWriteItem{
			{Delete: &types.Delete{TableName: &st.table, Key: key(cardLockPK(uid), validSK),
				ConditionExpression:       aws.String("student_id = :s"),
				ExpressionAttributeValues: map[string]types.AttributeValue{":s": s(studentID)}}},
			{Update: &types.Update{TableName: &st.table, Key: key(studentPK(studentID), "CARD#"+uid),
				UpdateExpression:          aws.String("SET valid_flg = :z, invalid_datetime = :t"),
				ExpressionAttributeValues: map[string]types.AttributeValue{":z": n(0), ":t": s(at.Format(domain.DatetimeLayout))}}},
		}})
		if err != nil && !conditionFailed(err) { // 条件に外れたら、すでに別の処理が無効にしている
			return err
		}
	}
	return nil
}
