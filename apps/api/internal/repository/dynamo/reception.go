package dynamo

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/domain"
	"github.com/ShuMasui/softwareengineering-c/apps/api/internal/repository"
)

type attendanceItem struct {
	keys
	ClassID           string `dynamodbav:"class_id"`
	AttendanceStatus  int    `dynamodbav:"attendance_status"`
	TouchDatetime     string `dynamodbav:"touch_datetime,omitempty"`
	InputDiv          int    `dynamodbav:"input_div"`
	LastUpdateVersion int    `dynamodbav:"last_update_version"`
}

type touchItem struct {
	keys
	CardUID       string `dynamodbav:"card_uid"`
	ResultDiv     int    `dynamodbav:"result_div"`
	TouchDatetime string `dynamodbav:"touch_datetime"`
}

func newAttendanceItem(a domain.Attendance) attendanceItem {
	return attendanceItem{
		keys: keys{
			PK: sessionPK(a.SessionID), SK: "STUDENT#" + a.StudentID,
			GSI1PK: "STUDENT#" + a.StudentID, GSI1SK: "ATT#" + a.ClassID + "#" + a.SessionStart,
			GSI2PK: classPK(a.ClassID), GSI2SK: "ATT#" + a.StudentID + "#" + a.SessionStart,
		},
		ClassID: a.ClassID, AttendanceStatus: int(a.Status), TouchDatetime: a.TouchDatetime,
		InputDiv: int(a.InputDiv), LastUpdateVersion: a.Version,
	}
}

func newTouchItem(l domain.TouchLog) touchItem {
	return touchItem{
		keys:    keys{PK: sessionPK(l.SessionID), SK: "TOUCH#" + l.ID, GSI2PK: "CARD#" + l.CardUID, GSI2SK: "TOUCH#" + l.ID},
		CardUID: l.CardUID, ResultDiv: int(l.ResultDiv), TouchDatetime: l.TouchDatetime,
	}
}

func (st *Store) StartReception(ctx context.Context, sessionID string) error {
	// 終了時刻を索引のソートキーにする。基本表の値を使うので、条件付き更新の前に読む。
	sess, err := st.GetSession(ctx, sessionID)
	if err != nil {
		return err
	}
	_, err = st.db.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName: &st.table, Key: key(sessionPK(sessionID), metaSK),
		ConditionExpression: aws.String("reception_status = :ns AND session_div <> :cx AND end_datetime = :end"),
		UpdateExpression:    aws.String("SET reception_status = :open, GSI2PK = :r, GSI2SK = :end"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":ns": n(int(domain.ReceptionNotStarted)), ":cx": n(int(domain.SessionCancelled)),
			":open": n(int(domain.ReceptionOpen)), ":r": s("RECEIVING"), ":end": s(sess.End),
		},
	})
	if conditionFailed(err) {
		return repository.ErrSessionStarted
	}
	return err
}

func (st *Store) ValidCardStudent(ctx context.Context, cardUID string) (string, error) {
	var l cardLockItem
	if ok, err := st.get(ctx, cardLockPK(cardUID), validSK, &l); err != nil || !ok {
		return "", notFound(err, ok)
	}
	return l.StudentID, nil
}

func (st *Store) RecordTouch(ctx context.Context, a domain.Attendance, log domain.TouchLog) error {
	// touch_id を冪等トークンにする。通信の再試行で、書き込み済みの申告を「申告済み」と誤判定しない。
	_, err := st.db.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{ClientRequestToken: aws.String(log.ID), TransactItems: []types.TransactWriteItem{
		{ConditionCheck: &types.ConditionCheck{TableName: &st.table, Key: key(sessionPK(a.SessionID), metaSK),
			ConditionExpression:       aws.String("reception_status = :open"),
			ExpressionAttributeValues: map[string]types.AttributeValue{":open": n(int(domain.ReceptionOpen))}}},
		{Put: &types.Put{TableName: &st.table, ConditionExpression: aws.String("attribute_not_exists(PK)"), Item: marshal(newAttendanceItem(a))}},
		{Put: &types.Put{TableName: &st.table, ConditionExpression: aws.String("attribute_not_exists(PK)"), Item: marshal(newTouchItem(log))}},
	}})
	if err == nil {
		return nil
	}
	if reasons := cancelReasons(err); reasons != nil {
		// 受付状態の条件を先に見る。外れていれば、出欠の有無によらず締切後。
		if reasons[0] == "ConditionalCheckFailed" {
			return repository.ErrReceptionClosed
		}
		if reasons[1] == "ConditionalCheckFailed" {
			return repository.ErrAlreadyReported
		}
	}
	return err
}

// cancelReasons はトランザクションの取消理由（項目順）。取消でなければ nil。
func cancelReasons(err error) []string {
	var tce *types.TransactionCanceledException
	if !asErr(err, &tce) {
		return nil
	}
	out := make([]string, len(tce.CancellationReasons))
	for i, r := range tce.CancellationReasons {
		if r.Code != nil {
			out[i] = *r.Code
		}
	}
	return out
}

func (st *Store) PutTouchLog(ctx context.Context, l domain.TouchLog) error {
	_, err := st.db.PutItem(ctx, &dynamodb.PutItemInput{TableName: &st.table, Item: marshal(newTouchItem(l)),
		ConditionExpression: aws.String("attribute_not_exists(PK)")})
	return err
}

func (st *Store) ListTouchLogs(ctx context.Context, sessionID string) ([]domain.TouchLog, error) {
	var items []touchItem
	err := st.query(ctx, &dynamodb.QueryInput{
		KeyConditionExpression:    aws.String("PK = :p AND begins_with(SK, :t)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{":p": s(sessionPK(sessionID)), ":t": s("TOUCH#")},
		ConsistentRead:            aws.Bool(true),
	}, &items)
	if err != nil {
		return nil, err
	}
	out := make([]domain.TouchLog, len(items))
	for i, it := range items {
		out[i] = domain.TouchLog{ID: it.SK[len("TOUCH#"):], SessionID: sessionID, CardUID: it.CardUID,
			ResultDiv: domain.ResultDiv(it.ResultDiv), TouchDatetime: it.TouchDatetime}
	}
	return out, nil
}

func (st *Store) ListAttendances(ctx context.Context, sessionID string) ([]domain.Attendance, error) {
	var items []attendanceItem
	err := st.query(ctx, &dynamodb.QueryInput{
		KeyConditionExpression:    aws.String("PK = :p AND begins_with(SK, :t)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{":p": s(sessionPK(sessionID)), ":t": s("STUDENT#")},
		ConsistentRead:            aws.Bool(true),
	}, &items)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Attendance, len(items))
	for i, it := range items {
		out[i] = domain.Attendance{SessionID: sessionID, StudentID: it.SK[len("STUDENT#"):], ClassID: it.ClassID,
			Status: domain.AttendanceStatus(it.AttendanceStatus), TouchDatetime: it.TouchDatetime,
			InputDiv: domain.InputDiv(it.InputDiv), Version: it.LastUpdateVersion}
	}
	return out, nil
}

func (st *Store) count(ctx context.Context, in *dynamodb.QueryInput) (int, error) {
	in.TableName = &st.table
	in.Select = types.SelectCount
	total := 0
	p := dynamodb.NewQueryPaginator(st.db, in)
	for p.HasMorePages() {
		page, err := p.NextPage(ctx)
		if err != nil {
			return 0, err
		}
		total += int(page.Count)
	}
	return total, nil
}

func (st *Store) CountTouched(ctx context.Context, sessionID string) (int, error) {
	return st.count(ctx, &dynamodb.QueryInput{
		KeyConditionExpression:    aws.String("PK = :p AND begins_with(SK, :t)"),
		FilterExpression:          aws.String("input_div = :c"),
		ExpressionAttributeValues: map[string]types.AttributeValue{":p": s(sessionPK(sessionID)), ":t": s("STUDENT#"), ":c": n(int(domain.InputCard))},
		ConsistentRead:            aws.Bool(true),
	})
}

func (st *Store) CountEnrolled(ctx context.Context, classID string) (int, error) {
	return st.count(ctx, &dynamodb.QueryInput{
		KeyConditionExpression:    aws.String("PK = :p AND begins_with(SK, :t)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{":p": s(classPK(classID)), ":t": s("STUDENT#")},
		ConsistentRead:            aws.Bool(true),
	})
}

func (st *Store) ListEnrolledStudentIDs(ctx context.Context, classID string) ([]string, error) {
	var items []memberItem
	err := st.query(ctx, &dynamodb.QueryInput{
		KeyConditionExpression:    aws.String("PK = :p AND begins_with(SK, :t)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{":p": s(classPK(classID)), ":t": s("STUDENT#")},
		ConsistentRead:            aws.Bool(true),
	}, &items)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(items))
	for i, it := range items {
		ids[i] = it.SK[len("STUDENT#"):]
	}
	return ids, nil
}

func (st *Store) ListTeacherClassIDs(ctx context.Context, teacherID string) ([]string, error) {
	var items []memberItem
	err := st.query(ctx, &dynamodb.QueryInput{
		IndexName:                 aws.String("GSI1"),
		KeyConditionExpression:    aws.String("GSI1PK = :p AND begins_with(GSI1SK, :c)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{":p": s("TEACHER#" + teacherID), ":c": s("CLASS#")},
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

func (st *Store) CloseReception(ctx context.Context, sessionID string) error {
	_, err := st.db.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName: &st.table, Key: key(sessionPK(sessionID), metaSK),
		ConditionExpression:       aws.String("reception_status IN (:open, :closed)"),
		UpdateExpression:          aws.String("SET reception_status = :closed"), // 索引（GSI2）は残す
		ExpressionAttributeValues: map[string]types.AttributeValue{":open": n(int(domain.ReceptionOpen)), ":closed": n(int(domain.ReceptionClosed))},
	})
	if conditionFailed(err) {
		return repository.ErrReceptionClosed
	}
	return err
}

func (st *Store) CreateAutoAbsence(ctx context.Context, a domain.Attendance) (bool, error) {
	_, err := st.db.PutItem(ctx, &dynamodb.PutItemInput{TableName: &st.table, Item: marshal(newAttendanceItem(a)),
		ConditionExpression: aws.String("attribute_not_exists(PK)")})
	if conditionFailed(err) {
		return false, nil
	}
	return err == nil, err
}

func (st *Store) FinishClose(ctx context.Context, sessionID string) error {
	_, err := st.db.UpdateItem(ctx, &dynamodb.UpdateItemInput{
		TableName: &st.table, Key: key(sessionPK(sessionID), metaSK),
		ConditionExpression:       aws.String("reception_status = :closed"),
		UpdateExpression:          aws.String("REMOVE GSI2PK, GSI2SK"),
		ExpressionAttributeValues: map[string]types.AttributeValue{":closed": n(int(domain.ReceptionClosed))},
	})
	if conditionFailed(err) {
		return repository.ErrReceptionClosed
	}
	return err
}

func (st *Store) ListReceivingDue(ctx context.Context, now string) ([]domain.Session, error) {
	var items []sessionItem
	err := st.query(ctx, &dynamodb.QueryInput{
		IndexName:                 aws.String("GSI2"),
		KeyConditionExpression:    aws.String("GSI2PK = :r AND GSI2SK <= :now"),
		ExpressionAttributeValues: map[string]types.AttributeValue{":r": s("RECEIVING"), ":now": s(now)},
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
