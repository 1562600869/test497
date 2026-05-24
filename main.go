package main

import (
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Activity struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Anonymous   bool   `json:"anonymous"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
}

type Dimension struct {
	ID         int64   `json:"id"`
	ActivityID int64   `json:"activity_id"`
	Name       string  `json:"name"`
	Weight     float64 `json:"weight"`
}

type Group struct {
	ID         int64    `json:"id"`
	ActivityID int64    `json:"activity_id"`
	Name       string   `json:"name"`
	Members    []string `json:"members"`
}

type ReviewRelation struct {
	ID            int64 `json:"id"`
	ActivityID    int64 `json:"activity_id"`
	ReviewerID    int64 `json:"reviewer_group_id"`
	RevieweeID    int64 `json:"reviewee_group_id"`
}

type ScoreRecord struct {
	ID            int64  `json:"id"`
	ActivityID    int64  `json:"activity_id"`
	ReviewerID    int64  `json:"reviewer_group_id"`
	RevieweeID    int64  `json:"reviewee_group_id"`
	DimensionID   int64  `json:"dimension_id"`
	Score         int    `json:"score"`
	Comment       string `json:"comment"`
	CreatedAt     string `json:"created_at"`
}

type DimensionScore struct {
	DimensionID int64   `json:"dimension_id"`
	Name        string  `json:"name"`
	AvgScore    float64 `json:"avg_score"`
	Weight      float64 `json:"weight"`
}

type GroupResult struct {
		GroupID          int64             `json:"group_id"`
		GroupName        string            `json:"group_name"`
		Members          []string          `json:"members"`
		DimensionScores  []DimensionScore  `json:"dimension_scores"`
		WeightedTotal    *float64          `json:"weighted_total"`
		ReviewCount      int               `json:"review_count"`
	}

var db *sql.DB

func getReviewerGroupID(r *http.Request) (int64, bool) {
	cookie, err := r.Cookie("reviewer_group_id")
	if err != nil {
		return 0, false
	}
	id, err := strconv.ParseInt(cookie.Value, 10, 64)
	if err != nil {
		return 0, false
	}
	return id, true
}

func handleSetReviewerSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		errorResponse(w, "方法不允许", http.StatusMethodNotAllowed)
		return
	}
	activityID, err := getIntParam(r, "activityId")
	if err != nil {
		errorResponse(w, "无效的活动ID", http.StatusBadRequest)
		return
	}

	var data struct {
		GroupID int64 `json:"group_id"`
	}
	if err := parseBody(r, &data); err != nil {
		errorResponse(w, err.Error(), http.StatusBadRequest)
		return
	}

	var exists bool
	db.QueryRow("SELECT EXISTS(SELECT 1 FROM groups WHERE id = ? AND activity_id = ?)", data.GroupID, activityID).Scan(&exists)
	if !exists {
		errorResponse(w, "小组不存在", http.StatusBadRequest)
		return
	}

	cookie := &http.Cookie{
		Name:     "reviewer_group_id",
		Value:    strconv.FormatInt(data.GroupID, 10),
		Path:     "/",
		HttpOnly: true,
		MaxAge:   3600 * 24,
	}
	http.SetCookie(w, cookie)

	jsonResponse(w, map[string]string{"message": "session设置成功", "group_id": strconv.FormatInt(data.GroupID, 10)}, http.StatusOK)
}

func initDB() error {
	var err error
	db, err = sql.Open("sqlite3", "./peerreview.db")
	if err != nil {
		return err
	}

	statements := []string{
		`CREATE TABLE IF NOT EXISTS activities (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			description TEXT,
			anonymous BOOLEAN DEFAULT 0,
			status TEXT DEFAULT 'active',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS dimensions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			activity_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			weight REAL NOT NULL DEFAULT 1,
			FOREIGN KEY (activity_id) REFERENCES activities(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS groups (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			activity_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			members TEXT,
			FOREIGN KEY (activity_id) REFERENCES activities(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS review_relations (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			activity_id INTEGER NOT NULL,
			reviewer_group_id INTEGER NOT NULL,
			reviewee_group_id INTEGER NOT NULL,
			FOREIGN KEY (activity_id) REFERENCES activities(id) ON DELETE CASCADE,
			FOREIGN KEY (reviewer_group_id) REFERENCES groups(id) ON DELETE CASCADE,
			FOREIGN KEY (reviewee_group_id) REFERENCES groups(id) ON DELETE CASCADE,
			UNIQUE(activity_id, reviewer_group_id, reviewee_group_id)
		)`,
		`CREATE TABLE IF NOT EXISTS scores (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			activity_id INTEGER NOT NULL,
			reviewer_group_id INTEGER NOT NULL,
			reviewee_group_id INTEGER NOT NULL,
			dimension_id INTEGER NOT NULL,
			score INTEGER NOT NULL CHECK (score >= 1 AND score <= 10),
			comment TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (activity_id) REFERENCES activities(id) ON DELETE CASCADE,
			FOREIGN KEY (reviewer_group_id) REFERENCES groups(id) ON DELETE CASCADE,
			FOREIGN KEY (reviewee_group_id) REFERENCES groups(id) ON DELETE CASCADE,
			FOREIGN KEY (dimension_id) REFERENCES dimensions(id) ON DELETE CASCADE,
			UNIQUE(activity_id, reviewer_group_id, reviewee_group_id, dimension_id)
		)`,
	}

	for _, stmt := range statements {
		_, err = db.Exec(stmt)
		if err != nil {
			return err
		}
	}
	return nil
}

func jsonResponse(w http.ResponseWriter, data interface{}, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func errorResponse(w http.ResponseWriter, message string, status int) {
	jsonResponse(w, map[string]string{"error": message}, status)
}

func parseBody(r *http.Request, v interface{}) error {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	return json.Unmarshal(body, v)
}

func getIntParam(r *http.Request, key string) (int64, error) {
	val := r.URL.Query().Get(key)
	if val == "" {
		val = r.PathValue(key)
	}
	return strconv.ParseInt(val, 10, 64)
}

func handleActivities(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		rows, err := db.Query("SELECT id, name, description, anonymous, status, created_at FROM activities ORDER BY created_at DESC")
		if err != nil {
			errorResponse(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var activities []Activity
		for rows.Next() {
			var a Activity
			err := rows.Scan(&a.ID, &a.Name, &a.Description, &a.Anonymous, &a.Status, &a.CreatedAt)
			if err != nil {
				errorResponse(w, err.Error(), http.StatusInternalServerError)
				return
			}
			activities = append(activities, a)
		}
		jsonResponse(w, activities, http.StatusOK)

	case http.MethodPost:
		var a Activity
		if err := parseBody(r, &a); err != nil {
			errorResponse(w, err.Error(), http.StatusBadRequest)
			return
		}
		if a.Name == "" {
			errorResponse(w, "活动名称不能为空", http.StatusBadRequest)
			return
		}

		res, err := db.Exec("INSERT INTO activities (name, description, anonymous) VALUES (?, ?, ?)",
			a.Name, a.Description, a.Anonymous)
		if err != nil {
			errorResponse(w, err.Error(), http.StatusInternalServerError)
			return
		}
		a.ID, _ = res.LastInsertId()
		a.Status = "active"
		a.CreatedAt = time.Now().Format(time.RFC3339)
		jsonResponse(w, a, http.StatusCreated)
	}
}

func handleActivity(w http.ResponseWriter, r *http.Request) {
	id, err := getIntParam(r, "id")
	if err != nil {
		errorResponse(w, "无效的活动ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		var a Activity
		err := db.QueryRow("SELECT id, name, description, anonymous, status, created_at FROM activities WHERE id = ?", id).
			Scan(&a.ID, &a.Name, &a.Description, &a.Anonymous, &a.Status, &a.CreatedAt)
		if err == sql.ErrNoRows {
			errorResponse(w, "活动不存在", http.StatusNotFound)
			return
		}
		if err != nil {
			errorResponse(w, err.Error(), http.StatusInternalServerError)
			return
		}
		jsonResponse(w, a, http.StatusOK)

	case http.MethodPut:
		var a Activity
		if err := parseBody(r, &a); err != nil {
			errorResponse(w, err.Error(), http.StatusBadRequest)
			return
		}
		_, err := db.Exec("UPDATE activities SET name=?, description=?, anonymous=?, status=? WHERE id=?",
			a.Name, a.Description, a.Anonymous, a.Status, id)
		if err != nil {
			errorResponse(w, err.Error(), http.StatusInternalServerError)
			return
		}
		jsonResponse(w, map[string]string{"message": "更新成功"}, http.StatusOK)

	case http.MethodDelete:
		_, err := db.Exec("DELETE FROM activities WHERE id=?", id)
		if err != nil {
			errorResponse(w, err.Error(), http.StatusInternalServerError)
			return
		}
		jsonResponse(w, map[string]string{"message": "删除成功"}, http.StatusOK)
	}
}

func handleDimensions(w http.ResponseWriter, r *http.Request) {
	activityID, err := getIntParam(r, "activityId")
	if err != nil {
		errorResponse(w, "无效的活动ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		rows, err := db.Query("SELECT id, activity_id, name, weight FROM dimensions WHERE activity_id = ? ORDER BY id", activityID)
		if err != nil {
			errorResponse(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var dimensions []Dimension
		for rows.Next() {
			var d Dimension
			err := rows.Scan(&d.ID, &d.ActivityID, &d.Name, &d.Weight)
			if err != nil {
				errorResponse(w, err.Error(), http.StatusInternalServerError)
				return
			}
			dimensions = append(dimensions, d)
		}
		jsonResponse(w, dimensions, http.StatusOK)

	case http.MethodPost:
		var dimensions []Dimension
		if err := parseBody(r, &dimensions); err != nil {
			var single Dimension
			if err := parseBody(r, &single); err != nil {
				errorResponse(w, err.Error(), http.StatusBadRequest)
				return
			}
			dimensions = []Dimension{single}
		}

		tx, err := db.Begin()
		if err != nil {
			errorResponse(w, err.Error(), http.StatusInternalServerError)
			return
		}

		_, err = tx.Exec("DELETE FROM dimensions WHERE activity_id = ?", activityID)
		if err != nil {
			tx.Rollback()
			errorResponse(w, err.Error(), http.StatusInternalServerError)
			return
		}

		totalWeight := 0.0
		for _, d := range dimensions {
			if d.Name == "" {
				tx.Rollback()
				errorResponse(w, "维度名称不能为空", http.StatusBadRequest)
				return
			}
			if d.Weight < 0 {
				tx.Rollback()
				errorResponse(w, "权重不能为负数", http.StatusBadRequest)
				return
			}
			totalWeight += d.Weight
		}

		if totalWeight <= 0 {
			tx.Rollback()
			errorResponse(w, "权重之和必须大于0", http.StatusBadRequest)
			return
		}

		if totalWeight != 1.0 {
			tx.Rollback()
			errorResponse(w, fmt.Sprintf("所有权重之和必须等于1，当前为%.2f", totalWeight), http.StatusBadRequest)
			return
		}

		for _, d := range dimensions {
			_, err = tx.Exec("INSERT INTO dimensions (activity_id, name, weight) VALUES (?, ?, ?)",
				activityID, d.Name, d.Weight)
			if err != nil {
				tx.Rollback()
				errorResponse(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}

		tx.Commit()
		jsonResponse(w, map[string]string{"message": "保存成功"}, http.StatusOK)
	}
}

func parseMembers(membersStr string) []string {
	if membersStr == "" {
		return []string{}
	}
	var members []string
	json.Unmarshal([]byte(membersStr), &members)
	return members
}

func handleGroups(w http.ResponseWriter, r *http.Request) {
	activityID, err := getIntParam(r, "activityId")
	if err != nil {
		errorResponse(w, "无效的活动ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		rows, err := db.Query("SELECT id, activity_id, name, members FROM groups WHERE activity_id = ? ORDER BY id", activityID)
		if err != nil {
			errorResponse(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var groups []Group
		for rows.Next() {
			var g Group
			var membersStr string
			err := rows.Scan(&g.ID, &g.ActivityID, &g.Name, &membersStr)
			if err != nil {
				errorResponse(w, err.Error(), http.StatusInternalServerError)
				return
			}
			g.Members = parseMembers(membersStr)
			groups = append(groups, g)
		}
		jsonResponse(w, groups, http.StatusOK)

	case http.MethodPost:
		var g Group
		if err := parseBody(r, &g); err != nil {
			errorResponse(w, err.Error(), http.StatusBadRequest)
			return
		}
		if g.Name == "" {
			errorResponse(w, "小组名称不能为空", http.StatusBadRequest)
			return
		}

		membersJSON, _ := json.Marshal(g.Members)
		res, err := db.Exec("INSERT INTO groups (activity_id, name, members) VALUES (?, ?, ?)",
			activityID, g.Name, string(membersJSON))
		if err != nil {
			errorResponse(w, err.Error(), http.StatusInternalServerError)
			return
		}
		g.ID, _ = res.LastInsertId()
		g.ActivityID = activityID
		jsonResponse(w, g, http.StatusCreated)
	}
}

func handleGroup(w http.ResponseWriter, r *http.Request) {
	activityID, _ := getIntParam(r, "activityId")
	id, err := getIntParam(r, "id")
	if err != nil {
		errorResponse(w, "无效的小组ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodPut:
		var g Group
		if err := parseBody(r, &g); err != nil {
			errorResponse(w, err.Error(), http.StatusBadRequest)
			return
		}
		membersJSON, _ := json.Marshal(g.Members)
		_, err := db.Exec("UPDATE groups SET name=?, members=? WHERE id=? AND activity_id=?",
			g.Name, string(membersJSON), id, activityID)
		if err != nil {
			errorResponse(w, err.Error(), http.StatusInternalServerError)
			return
		}
		jsonResponse(w, map[string]string{"message": "更新成功"}, http.StatusOK)

	case http.MethodDelete:
		_, err := db.Exec("DELETE FROM groups WHERE id=? AND activity_id=?", id, activityID)
		if err != nil {
			errorResponse(w, err.Error(), http.StatusInternalServerError)
			return
		}
		jsonResponse(w, map[string]string{"message": "删除成功"}, http.StatusOK)
	}
}

func handleReviewRelations(w http.ResponseWriter, r *http.Request) {
	activityID, err := getIntParam(r, "activityId")
	if err != nil {
		errorResponse(w, "无效的活动ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		rows, err := db.Query(`SELECT rr.id, rr.activity_id, rr.reviewer_group_id, rr.reviewee_group_id
			FROM review_relations rr WHERE rr.activity_id = ? ORDER BY rr.id`, activityID)
		if err != nil {
			errorResponse(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var relations []ReviewRelation
		for rows.Next() {
			var rel ReviewRelation
			err := rows.Scan(&rel.ID, &rel.ActivityID, &rel.ReviewerID, &rel.RevieweeID)
			if err != nil {
				errorResponse(w, err.Error(), http.StatusInternalServerError)
				return
			}
			relations = append(relations, rel)
		}
		jsonResponse(w, relations, http.StatusOK)

	case http.MethodPost:
		var relations []ReviewRelation
		if err := parseBody(r, &relations); err != nil {
			errorResponse(w, err.Error(), http.StatusBadRequest)
			return
		}

		tx, err := db.Begin()
		if err != nil {
			errorResponse(w, err.Error(), http.StatusInternalServerError)
			return
		}

		_, err = tx.Exec("DELETE FROM review_relations WHERE activity_id = ?", activityID)
		if err != nil {
			tx.Rollback()
			errorResponse(w, err.Error(), http.StatusInternalServerError)
			return
		}

		for _, rel := range relations {
			if rel.ReviewerID == rel.RevieweeID {
				tx.Rollback()
				errorResponse(w, "不能设置自评关系", http.StatusBadRequest)
				return
			}
			_, err = tx.Exec(`INSERT OR IGNORE INTO review_relations 
				(activity_id, reviewer_group_id, reviewee_group_id) VALUES (?, ?, ?)`,
				activityID, rel.ReviewerID, rel.RevieweeID)
			if err != nil {
				tx.Rollback()
				errorResponse(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}

		tx.Commit()
		jsonResponse(w, map[string]string{"message": "保存成功"}, http.StatusOK)
	}
}

func handleGetReviewees(w http.ResponseWriter, r *http.Request) {
	activityID, err := getIntParam(r, "activityId")
	if err != nil {
		errorResponse(w, "无效的活动ID", http.StatusBadRequest)
		return
	}
	reviewerID, err := getIntParam(r, "reviewerId")
	if err != nil {
		errorResponse(w, "无效的评审小组ID", http.StatusBadRequest)
		return
	}

	rows, err := db.Query(`SELECT g.id, g.activity_id, g.name, g.members
		FROM review_relations rr
		JOIN groups g ON rr.reviewee_group_id = g.id
		WHERE rr.activity_id = ? AND rr.reviewer_group_id = ?
		ORDER BY g.id`, activityID, reviewerID)
	if err != nil {
		errorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var groups []Group
	for rows.Next() {
		var g Group
		var membersStr string
		err := rows.Scan(&g.ID, &g.ActivityID, &g.Name, &membersStr)
		if err != nil {
			errorResponse(w, err.Error(), http.StatusInternalServerError)
			return
		}
		g.Members = parseMembers(membersStr)
		groups = append(groups, g)
	}

	jsonResponse(w, groups, http.StatusOK)
}

func handleScores(w http.ResponseWriter, r *http.Request) {
	activityID, err := getIntParam(r, "activityId")
	if err != nil {
		errorResponse(w, "无效的活动ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodPost:
		reviewerID, ok := getReviewerGroupID(r)
		if !ok {
			errorResponse(w, "请先选择您的小组", http.StatusUnauthorized)
			return
		}

		var scores []ScoreRecord
		if err := parseBody(r, &scores); err != nil {
			errorResponse(w, err.Error(), http.StatusBadRequest)
			return
		}

		var status string
		db.QueryRow("SELECT status FROM activities WHERE id = ?", activityID).Scan(&status)
		if status == "closed" {
			errorResponse(w, "活动已结束，无法评分", http.StatusBadRequest)
			return
		}

		for _, s := range scores {
			if reviewerID == s.RevieweeID {
				errorResponse(w, "不能给自己小组打分", http.StatusForbidden)
				return
			}
			if s.Score < 1 || s.Score > 10 {
				errorResponse(w, "分数必须在1-10之间", http.StatusBadRequest)
				return
			}
		}

		tx, err := db.Begin()
		if err != nil {
			errorResponse(w, err.Error(), http.StatusInternalServerError)
			return
		}

		for _, s := range scores {
			_, err = tx.Exec(`INSERT INTO scores 
				(activity_id, reviewer_group_id, reviewee_group_id, dimension_id, score, comment)
				VALUES (?, ?, ?, ?, ?, ?)
				ON CONFLICT(activity_id, reviewer_group_id, reviewee_group_id, dimension_id) 
				DO UPDATE SET score=excluded.score, comment=excluded.comment, created_at=CURRENT_TIMESTAMP`,
				activityID, reviewerID, s.RevieweeID, s.DimensionID, s.Score, s.Comment)
			if err != nil {
				tx.Rollback()
				errorResponse(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}

		tx.Commit()
		jsonResponse(w, map[string]string{"message": "评分成功"}, http.StatusOK)

	case http.MethodGet:
		reviewerID, _ := getIntParam(r, "reviewerId")
		revieweeID, _ := getIntParam(r, "revieweeId")

		rows, err := db.Query(`SELECT id, activity_id, reviewer_group_id, reviewee_group_id, 
			dimension_id, score, comment, created_at
			FROM scores WHERE activity_id = ? AND reviewer_group_id = ? AND reviewee_group_id = ?
			ORDER BY dimension_id`, activityID, reviewerID, revieweeID)
		if err != nil {
			errorResponse(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var scores []ScoreRecord
		for rows.Next() {
			var s ScoreRecord
			err := rows.Scan(&s.ID, &s.ActivityID, &s.ReviewerID, &s.RevieweeID,
				&s.DimensionID, &s.Score, &s.Comment, &s.CreatedAt)
			if err != nil {
				errorResponse(w, err.Error(), http.StatusInternalServerError)
				return
			}
			scores = append(scores, s)
		}
		jsonResponse(w, scores, http.StatusOK)
	}
}

func handleResults(w http.ResponseWriter, r *http.Request) {
	activityID, err := getIntParam(r, "activityId")
	if err != nil {
		errorResponse(w, "无效的活动ID", http.StatusBadRequest)
		return
	}

	var status string
	db.QueryRow("SELECT status FROM activities WHERE id = ?", activityID).Scan(&status)

	dimRows, err := db.Query("SELECT id, name, weight FROM dimensions WHERE activity_id = ? ORDER BY id", activityID)
	if err != nil {
		errorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer dimRows.Close()

	var dimensions []Dimension
	for dimRows.Next() {
		var d Dimension
		err := dimRows.Scan(&d.ID, &d.Name, &d.Weight)
		if err != nil {
			errorResponse(w, err.Error(), http.StatusInternalServerError)
			return
		}
		dimensions = append(dimensions, d)
	}

	groupRows, err := db.Query("SELECT id, name, members FROM groups WHERE activity_id = ? ORDER BY id", activityID)
	if err != nil {
		errorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer groupRows.Close()

	weightSum := 0.0
	for _, dim := range dimensions {
		weightSum += dim.Weight
	}

	var results []GroupResult
	for groupRows.Next() {
		var g Group
		var membersStr string
		err := groupRows.Scan(&g.ID, &g.Name, &membersStr)
		if err != nil {
			errorResponse(w, err.Error(), http.StatusInternalServerError)
			return
		}
		g.Members = parseMembers(membersStr)

		result := GroupResult{
			GroupID:   g.ID,
			GroupName: g.Name,
			Members:   g.Members,
		}

		hasAnyScore := false
		weightedTotal := 0.0
		simpleSum := 0.0
		simpleCnt := 0

		for _, dim := range dimensions {
			var avgScore float64
			var count int
			err := db.QueryRow(`SELECT AVG(score), COUNT(DISTINCT reviewer_group_id) 
				FROM scores WHERE activity_id = ? AND reviewee_group_id = ? AND dimension_id = ?`,
				activityID, g.ID, dim.ID).Scan(&avgScore, &count)
			if err != nil {
				avgScore = 0
			}

			ds := DimensionScore{
				DimensionID: dim.ID,
				Name:        dim.Name,
				AvgScore:    avgScore,
				Weight:      dim.Weight,
			}
			result.DimensionScores = append(result.DimensionScores, ds)

			if count > 0 {
				result.ReviewCount = count
			}

			if avgScore > 0 {
				hasAnyScore = true
				simpleSum += avgScore
				simpleCnt++
				if dim.Weight > 0 {
					weightedTotal += avgScore * dim.Weight
				}
			}
		}

		if hasAnyScore {
			if weightSum > 0 {
				val := weightedTotal
				result.WeightedTotal = &val
			} else {
				result.WeightedTotal = nil
			}
		}

		results = append(results, result)
	}

	jsonResponse(w, map[string]interface{}{
		"status":     status,
		"dimensions": dimensions,
		"results":    results,
	}, http.StatusOK)
}

func handleExportCSV(w http.ResponseWriter, r *http.Request) {
	activityID, err := getIntParam(r, "activityId")
	if err != nil {
		errorResponse(w, "无效的活动ID", http.StatusBadRequest)
		return
	}

	var activityName string
	db.QueryRow("SELECT name FROM activities WHERE id = ?", activityID).Scan(&activityName)

	dimRows, err := db.Query("SELECT id, name, weight FROM dimensions WHERE activity_id = ? ORDER BY id", activityID)
	if err != nil {
		errorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer dimRows.Close()

	var dimensions []Dimension
	for dimRows.Next() {
		var d Dimension
		err := dimRows.Scan(&d.ID, &d.Name, &d.Weight)
		if err != nil {
			errorResponse(w, err.Error(), http.StatusInternalServerError)
			return
		}
		dimensions = append(dimensions, d)
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s_评分结果.csv\"", activityName))

	writer := csv.NewWriter(w)
	defer writer.Flush()

	header := []string{"小组名称", "成员"}
	for _, d := range dimensions {
		header = append(header, fmt.Sprintf("%s(平均分)", d.Name))
	}
	header = append(header, "综合加权分", "参评人数")
	writer.Write(header)

	weightSum := 0.0
	for _, dim := range dimensions {
		weightSum += dim.Weight
	}

	groupRows, err := db.Query("SELECT id, name, members FROM groups WHERE activity_id = ? ORDER BY id", activityID)
	if err != nil {
		errorResponse(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer groupRows.Close()

	for groupRows.Next() {
		var groupID int64
		var groupName, membersStr string
		err := groupRows.Scan(&groupID, &groupName, &membersStr)
		if err != nil {
			continue
		}
		members := parseMembers(membersStr)

		row := []string{groupName, strings.Join(members, ", ")}
		weightedTotal := 0.0
		reviewCount := 0
		hasAnyScore := false

		for _, dim := range dimensions {
			var avgScore float64
			var count int
			db.QueryRow(`SELECT AVG(score), COUNT(DISTINCT reviewer_group_id) 
				FROM scores WHERE activity_id = ? AND reviewee_group_id = ? AND dimension_id = ?`,
				activityID, groupID, dim.ID).Scan(&avgScore, &count)

			row = append(row, fmt.Sprintf("%.2f", avgScore))

			if count > 0 {
				reviewCount = count
			}

			if avgScore > 0 {
				hasAnyScore = true
				if dim.Weight > 0 {
					weightedTotal += avgScore * dim.Weight
				}
			}
		}

		if hasAnyScore && weightSum > 0 {
			row = append(row, fmt.Sprintf("%.2f", weightedTotal), fmt.Sprintf("%d", reviewCount))
		} else {
			row = append(row, "-", fmt.Sprintf("%d", reviewCount))
		}
		writer.Write(row)
	}

	writer.Write([]string{})
	writer.Write([]string{"详细评分记录"})
	detailHeader := []string{"评审小组", "被评小组", "评分维度", "分数", "评语", "评分时间"}
	writer.Write(detailHeader)

	scoreRows, err := db.Query(`SELECT rg.name as rname, eg.name as ename, d.name, s.score, s.comment, s.created_at
		FROM scores s
		JOIN groups rg ON s.reviewer_group_id = rg.id
		JOIN groups eg ON s.reviewee_group_id = eg.id
		JOIN dimensions d ON s.dimension_id = d.id
		WHERE s.activity_id = ?
		ORDER BY s.created_at`, activityID)
	if err != nil {
		return
	}
	defer scoreRows.Close()

	var anonymous bool
	db.QueryRow("SELECT anonymous FROM activities WHERE id = ?", activityID).Scan(&anonymous)

	for scoreRows.Next() {
		var rname, ename, dname, comment, createdAt string
		var score int
		err := scoreRows.Scan(&rname, &ename, &dname, &score, &comment, &createdAt)
		if err != nil {
			continue
		}
		if anonymous {
			rname = "匿名"
		}
		writer.Write([]string{rname, ename, dname, fmt.Sprintf("%d", score), comment, createdAt})
	}
}

func main() {
	if err := initDB(); err != nil {
		fmt.Printf("数据库初始化失败: %v\n", err)
		return
	}
	defer db.Close()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.ServeFile(w, r, "./static/index.html")
			return
		}
		http.FileServer(http.Dir("./static")).ServeHTTP(w, r)
	})

	http.HandleFunc("/api/activities", handleActivities)
	http.HandleFunc("/api/activities/{id}", handleActivity)
	http.HandleFunc("/api/activities/{activityId}/dimensions", handleDimensions)
	http.HandleFunc("/api/activities/{activityId}/groups", handleGroups)
	http.HandleFunc("/api/activities/{activityId}/groups/{id}", handleGroup)
	http.HandleFunc("/api/activities/{activityId}/relations", handleReviewRelations)
	http.HandleFunc("/api/activities/{activityId}/reviewees/{reviewerId}", handleGetReviewees)
	http.HandleFunc("/api/activities/{activityId}/set-reviewer", handleSetReviewerSession)
	http.HandleFunc("/api/activities/{activityId}/scores", handleScores)
	http.HandleFunc("/api/activities/{activityId}/results", handleResults)
	http.HandleFunc("/api/activities/{activityId}/export", handleExportCSV)

	fmt.Println("服务器启动: http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
