package repository

import (
	"context"
	"database/sql"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/persistence/sqlc"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/utils"
)

type scheduleRepository struct {
	writeDB      *sql.DB
	readDB       *sql.DB
	writeQueries *sqlc.Queries
	readQueries  *sqlc.Queries
}

func (sr *scheduleRepository) GetSchedulesByClassIDs(ctx context.Context, classIDs []int32) (*[]entity.Schedule, error) {
	schedules, err := sr.readQueries.GetScheduleByClassIDs(ctx, classIDs)
	if err != nil {
		return nil, err
	}

	var scheduleEntities []entity.Schedule
	for _, s := range schedules {
		scheduleEntities = append(scheduleEntities, entity.Schedule{
			ScheduleID:   s.ScheduleID,
			ClassID:      s.ClassID,
			SubjectID:    s.SubjectID,
			ClassGroup:   s.ClassGroup,
			DayOfWeek:    s.DayOfWeek,
			PeriodStart:  s.PeriodStart,
			PeriodEnd:    s.PeriodEnd,
			RoomID:       s.RoomID,
			Campus:       s.Campus,
			Weeks: 		  *utils.FromNullString(s.Weeks),
			WeeksMask:    s.WeeksMask, // Direct bitmask passthrough
			RoomName:     *utils.FromNullString(s.RoomName),
			RoomBuilding: *utils.FromNullString(s.RoomBuilding),
			SubjectTitle: *utils.FromNullString(s.SubjectTitle),
		})
	}

	return &scheduleEntities, nil
}

func NewScheduleRepository(writeDB *sql.DB, readDB *sql.DB) repository.ScheduleRepository {
	return &scheduleRepository{
		writeQueries: sqlc.New(writeDB),
		readQueries:  sqlc.New(readDB),
		writeDB:      writeDB,
		readDB:       readDB,
	}
}
