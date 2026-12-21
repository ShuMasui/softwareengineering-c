package dynamo

import (
	"context"
	"sort"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/domain"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/repository"
)

type classItem struct {
	keys
	SubjectName       string `dynamodbav:"subject_name"`
	RoomName          string `dynamodbav:"room_name"`
	SessionHours      int    `dynamodbav:"session_hours"`
	AbsenceLimitHours int    `dynamodbav:"absence_limit_hours"`
}

type memberItem struct{ keys }

type sessionItem struct {
	keys
	ClassID         string `dynamodbav:"class_id"`
	StartDatetime   string `dynamodbav:"start_datetime"`
	EndDatetime     string `dynamodbav:"end_datetime"`
	SessionDiv      int    `dynamodbav:"session_div"`
	ReceptionStatus int    `dynamodbav:"reception_status"`
}

type periodItem struct {
	keys
	StartTm string `dynamodbav:"start_tm"`
	EndTm   string `dynamodbav:"end_tm"`
}

func newClassItem(c domain.Class) classItem {
	return classItem{keys{PK: classPK(c.ID), SK: metaSK, GSI1PK: "ALL_CLASS", GSI1SK: c.ID},
		c.SubjectName, c.RoomName, c.SessionHours, c.AbsenceLimitHours}
}

func newSessionItem(x domain.Session) sessionItem {
	it := sessionItem{
		keys: keys{PK: sessionPK(x.ID), SK: metaSK,
			GSI1PK: classPK(x.ClassID), GSI1SK: sessionGSI1SK(x.Start, x.ID)},
		ClassID: x.ClassID, StartDatetime: x.Start, EndDatetime: x.End,
		SessionDiv: int(x.Div), ReceptionStatus: int(x.ReceptionStatus),
	}
	if x.ReceptionStatus == domain.ReceptionOpen {
		it.GSI2PK, it.GSI2SK = "RECEIVING", x.End
	}
	return it
}

func (it sessionItem) toDomain() domain.Session {
	return domain.Session{ID: it.PK[len("SESSION#"):], ClassID: it.ClassID, Start: it.StartDatetime, End: it.EndDatetime,
		Div: domain.SessionDiv(it.SessionDiv), ReceptionStatus: domain.ReceptionStatus(it.ReceptionStatus)}
}

func teacherMemberItem(classID, teacherID string) memberItem {
	return memberItem{keys{PK: classPK(classID), SK: "TEACHER#" + teacherID,
		GSI1PK: "TEACHER#" + teacherID, GSI1SK: classPK(classID)}}
}

func (st *Store) CreateClass(ctx context.Context, c domain.Class, teacherID string, sessions []domain.Session) error {
	items := []types.TransactWriteItem{
		{Put: &types.Put{TableName: &st.table, ConditionExpression: aws.String("attribute_not_exists(PK)"), Item: marshal(newClassItem(c))}},
		{Put: &types.Put{TableName: &st.table, Item: marshal(teacherMemberItem(c.ID, teacherID))}},
	}
	for _, x := range sessions {
		items = append(items, types.TransactWriteItem{Put: &types.Put{TableName: &st.table, Item: marshal(newSessionItem(x))}})
	}
	_, err := st.db.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{TransactItems: items})
	return err
}

func (st *Store) GetClass(ctx context.Context, id string) (domain.Class, error) {
	var it classItem
	if ok, err := st.get(ctx, classPK(id), metaSK, &it); err != nil || !ok {
		return domain.Class{}, notFound(err, ok)
	}
	return domain.Class{ID: id, SubjectName: it.SubjectName, RoomName: it.RoomName,
		SessionHours: it.SessionHours, AbsenceLimitHours: it.AbsenceLimitHours}, nil
}

func (st *Store) UpdateClass(ctx context.Context, c domain.Class) error {
	_, err := st.db.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName: &st.table, Key: key(classPK(c.ID), metaSK),
		ConditionExpression: aws.String("attribute_exists(PK)"),
		UpdateExpression:    aws.String("SET subject_name = :a, room_name = :b, session_hours = :c, absence_limit_hours = :d"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":a": s(c.SubjectName), ":b": s(c.RoomName), ":c": n(c.SessionHours), ":d": n(c.AbsenceLimitHours)},
	})
	if conditionFailed(err) {
		return repository.ErrNotFound
	}
	return err
}

func (st *Store) putMember(ctx context.Context, m memberItem) error {
	_, err := st.db.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: &st.table, Item: marshal(m), ConditionExpression: aws.String("attribute_not_exists(PK)")})
	if conditionFailed(err) {
		return repository.ErrDuplicate
	}
	return err
}

func (st *Store) AddTeacher(ctx context.Context, classID, teacherID string) error {
	return st.putMember(ctx, teacherMemberItem(classID, teacherID))
}

func (st *Store) Enroll(ctx context.Context, classID, studentID string) error {
	return st.putMember(ctx, memberItem{keys{PK: classPK(classID), SK: "STUDENT#" + studentID,
		GSI1PK: "STUDENT#" + studentID, GSI1SK: classPK(classID)}})
}

func (st *Store) IsTeacherOfClass(ctx context.Context, classID, teacherID string) (bool, error) {
	var m memberItem
	return st.get(ctx, classPK(classID), "TEACHER#"+teacherID, &m)
}

func (st *Store) IsEnrolled(ctx context.Context, classID, studentID string) (bool, error) {
	var m memberItem
	return st.get(ctx, classPK(classID), "STUDENT#"+studentID, &m)
}

func (st *Store) GetSession(ctx context.Context, id string) (domain.Session, error) {
	var it sessionItem
	if ok, err := st.get(ctx, sessionPK(id), metaSK, &it); err != nil || !ok {
		return domain.Session{}, notFound(err, ok)
	}
	return it.toDomain(), nil
}

func (st *Store) ListSessions(ctx context.Context, classID string) ([]domain.Session, error) {
	var items []sessionItem
	err := st.query(ctx, &dynamodb.QueryInput{
		IndexName:                 aws.String("GSI1"),
		KeyConditionExpression:    aws.String("GSI1PK = :p AND begins_with(GSI1SK, :s)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{":p": s(classPK(classID)), ":s": s("SESSION#")},
	}, &items)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Session, len(items))
	for i, it := range items {
		out[i] = it.toDomain()
	}
	return out, nil
}

func (st *Store) CreateSession(ctx context.Context, x domain.Session) error {
	_, err := st.db.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: &st.table, Item: marshal(newSessionItem(x)), ConditionExpression: aws.String("attribute_not_exists(PK)")})
	return err
}

func (st *Store) UpdateSession(ctx context.Context, x domain.Session) (domain.Session, error) {
	_, err := st.db.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName: &st.table, Key: key(sessionPK(x.ID), metaSK),
		ConditionExpression: aws.String("reception_status = :ns"),
		UpdateExpression:    aws.String("SET start_datetime = :a, end_datetime = :b, session_div = :c, GSI1SK = :g"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":ns": n(int(domain.ReceptionNotStarted)), ":a": s(x.Start), ":b": s(x.End), ":c": n(int(x.Div)),
			":g": s(sessionGSI1SK(x.Start, x.ID))},
	})
	if conditionFailed(err) {
		if _, gerr := st.GetSession(ctx, x.ID); gerr != nil {
			return domain.Session{}, gerr // 存在しなければ ErrNotFound
		}
		return domain.Session{}, repository.ErrSessionStarted
	}
	if err != nil {
		return domain.Session{}, err
	}
	return st.GetSession(ctx, x.ID)
}

// SeedPeriods は時限の初期データを書く（何度流してもよい）。
func (st *Store) SeedPeriods(ctx context.Context, periods []domain.Period) error {
	for _, p := range periods {
		_, err := st.db.PutItem(ctx, &dynamodb.PutItemInput{TableName: &st.table,
			Item: marshal(periodItem{keys{PK: periodPK(p.Seq), SK: metaSK}, p.StartTm, p.EndTm})})
		if err != nil {
			return err
		}
	}
	return nil
}

// ListPeriods は時限を番号順に返す。時限は1〜9限まで読む（アクセスパターンは固定キーの取得だけ）。
func (st *Store) ListPeriods(ctx context.Context) ([]domain.Period, error) {
	var ks []map[string]types.AttributeValue
	for i := 1; i <= 9; i++ {
		ks = append(ks, key(periodPK(i), metaSK))
	}
	res, err := st.db.BatchGetItem(ctx, &dynamodb.BatchGetItemInput{
		RequestItems: map[string]types.KeysAndAttributes{st.table: {Keys: ks, ConsistentRead: aws.Bool(true)}}})
	if err != nil {
		return nil, err
	}
	var out []domain.Period
	for _, m := range res.Responses[st.table] {
		var it periodItem
		if err := unmarshal(m, &it); err != nil {
			return nil, err
		}
		var seq int
		for _, c := range it.PK[len("PERIOD#"):] {
			seq = seq*10 + int(c-'0')
		}
		out = append(out, domain.Period{Seq: seq, StartTm: it.StartTm, EndTm: it.EndTm})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Seq < out[j].Seq })
	return out, nil
}
