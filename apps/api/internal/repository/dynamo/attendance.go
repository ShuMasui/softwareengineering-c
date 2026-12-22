package dynamo

import (
	"context"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/domain"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/repository"
)

type historyItem struct {
	keys
	BeforeStatus  int    `dynamodbav:"before_status"`
	AfterStatus   int    `dynamodbav:"after_status"`
	ReasonRemarks string `dynamodbav:"reason_remarks"`
	TeacherID     string `dynamodbav:"teacher_id"`
}

func historySK(studentID, at string) string { return "HISTORY#" + studentID + "#" + at }

func (it attendanceItem) toDomain(sessionID, studentID string) domain.Attendance {
	return domain.Attendance{SessionID: sessionID, StudentID: studentID, ClassID: it.ClassID,
		Status: domain.AttendanceStatus(it.AttendanceStatus), TouchDatetime: it.TouchDatetime,
		InputDiv: domain.InputDiv(it.InputDiv), Version: it.LastUpdateVersion}
}

func (st *Store) GetAttendance(ctx context.Context, sessionID, studentID string) (domain.Attendance, bool, error) {
	var it attendanceItem
	ok, err := st.get(ctx, sessionPK(sessionID), "STUDENT#"+studentID, &it)
	if err != nil || !ok {
		return domain.Attendance{}, false, err
	}
	return it.toDomain(sessionID, studentID), true, nil
}

func (st *Store) FixAttendance(ctx context.Context, a domain.Attendance, expectedVersion int, h domain.AttendanceHistory) error {
	var first types.TransactWriteItem
	if expectedVersion == 0 {
		first = types.TransactWriteItem{Put: &types.Put{TableName: &st.table,
			ConditionExpression: aws.String("attribute_not_exists(PK)"), Item: marshal(newAttendanceItem(a))}}
	} else {
		first = types.TransactWriteItem{Update: &types.Update{TableName: &st.table,
			Key:                 key(sessionPK(a.SessionID), "STUDENT#"+a.StudentID),
			ConditionExpression: aws.String("last_update_version = :v"),
			UpdateExpression:    aws.String("SET attendance_status = :s, input_div = :i, last_update_version = :nv"),
			ExpressionAttributeValues: map[string]types.AttributeValue{
				":v": n(expectedVersion), ":s": n(int(a.Status)), ":i": n(int(a.InputDiv)), ":nv": n(a.Version)}}}
	}
	hist := historyItem{keys: keys{PK: sessionPK(h.SessionID), SK: historySK(h.StudentID, h.UpdateDatetime)},
		BeforeStatus: int(h.Before), AfterStatus: int(h.After), ReasonRemarks: h.Reason, TeacherID: h.TeacherID}
	_, err := st.db.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{TransactItems: []types.TransactWriteItem{
		first,
		{Put: &types.Put{TableName: &st.table, ConditionExpression: aws.String("attribute_not_exists(PK)"), Item: marshal(hist)}},
	}})
	if reasons := cancelReasons(err); reasons != nil {
		if reasons[0] == "ConditionalCheckFailed" {
			return repository.ErrVersionConflict // 履歴も書かれない
		}
		if reasons[1] == "ConditionalCheckFailed" {
			return repository.ErrDuplicate // 同じ履歴キー。上書きしない
		}
	}
	return err
}

func (st *Store) ListHistory(ctx context.Context, sessionID, studentID string) ([]domain.AttendanceHistory, error) {
	var items []historyItem
	err := st.query(ctx, &dynamodb.QueryInput{
		KeyConditionExpression: aws.String("PK = :p AND begins_with(SK, :h)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":p": s(sessionPK(sessionID)), ":h": s("HISTORY#" + studentID + "#")},
		ConsistentRead: aws.Bool(true),
	}, &items)
	if err != nil {
		return nil, err
	}
	out := make([]domain.AttendanceHistory, len(items))
	for i, it := range items {
		out[i] = domain.AttendanceHistory{SessionID: sessionID, StudentID: studentID,
			UpdateDatetime: strings.TrimPrefix(it.SK, "HISTORY#"+studentID+"#"),
			Before:         domain.AttendanceStatus(it.BeforeStatus), After: domain.AttendanceStatus(it.AfterStatus),
			Reason: it.ReasonRemarks, TeacherID: it.TeacherID}
	}
	return out, nil
}

func (st *Store) ListStudentAttendances(ctx context.Context, studentID, classID string) ([]domain.Attendance, error) {
	var items []attendanceItem
	err := st.query(ctx, &dynamodb.QueryInput{
		IndexName:              aws.String("GSI1"),
		KeyConditionExpression: aws.String("GSI1PK = :p AND begins_with(GSI1SK, :a)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":p": s("STUDENT#" + studentID), ":a": s("ATT#" + classID + "#")},
	}, &items)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Attendance, len(items))
	for i, it := range items {
		a := it.toDomain(it.PK[len("SESSION#"):], studentID)
		a.SessionStart = it.GSI1SK[len("ATT#"+classID+"#"):]
		out[i] = a
	}
	return out, nil
}

func (st *Store) ListClassAttendances(ctx context.Context, classID string) ([]domain.Attendance, error) {
	var items []attendanceItem
	err := st.query(ctx, &dynamodb.QueryInput{
		IndexName:              aws.String("GSI2"),
		KeyConditionExpression: aws.String("GSI2PK = :p AND begins_with(GSI2SK, :a)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":p": s(classPK(classID)), ":a": s("ATT#")},
	}, &items)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Attendance, len(items))
	for i, it := range items {
		// GSI2SK は ATT#{student_id}#{start_datetime}。学生IDに # は含まれない（UUID）。
		rest := it.GSI2SK[len("ATT#"):]
		sid, start, _ := strings.Cut(rest, "#")
		a := it.toDomain(it.PK[len("SESSION#"):], sid)
		a.SessionStart = start
		out[i] = a
	}
	return out, nil
}

func (st *Store) ListStudentClassIDs(ctx context.Context, studentID string) ([]string, error) {
	var items []memberItem
	err := st.query(ctx, &dynamodb.QueryInput{
		IndexName:              aws.String("GSI1"),
		KeyConditionExpression: aws.String("GSI1PK = :p AND begins_with(GSI1SK, :c)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":p": s("STUDENT#" + studentID), ":c": s("CLASS#")},
	}, &items)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(items))
	for i, it := range items {
		ids[i] = it.GSI1SK[len("CLASS#"):]
	}
	return ids, nil
}

// GetStudentsByIDs は BatchGetItem（100件ずつ）で学生の基本情報を取る。取れなかったキーは再試行する。
func (st *Store) GetStudentsByIDs(ctx context.Context, ids []string) (map[string]domain.Student, error) {
	out := make(map[string]domain.Student, len(ids))
	for from := 0; from < len(ids); from += 100 {
		to := min(from+100, len(ids))
		keysToGet := make([]map[string]types.AttributeValue, 0, to-from)
		for _, id := range ids[from:to] {
			keysToGet = append(keysToGet, key(studentPK(id), metaSK))
		}
		req := map[string]types.KeysAndAttributes{st.table: {Keys: keysToGet, ConsistentRead: aws.Bool(true)}}
		for len(req) > 0 {
			res, err := st.db.BatchGetItem(ctx, &dynamodb.BatchGetItemInput{RequestItems: req})
			if err != nil {
				return nil, err
			}
			for _, m := range res.Responses[st.table] {
				var it studentItem
				if err := unmarshal(m, &it); err != nil {
					return nil, err
				}
				id := it.PK[len("STUDENT#"):]
				out[id] = domain.Student{ID: id, Cd: it.StudentCd, Name: it.StudentName}
			}
			req = res.UnprocessedKeys
		}
	}
	return out, nil
}
