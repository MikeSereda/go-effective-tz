package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"mikesereda/go-gin/modules/apperrors"
	"mikesereda/go-gin/modules/subscriptions/models"
	"strconv"
	"strings"

	"github.com/lib/pq"
)

func (repo *SubsRepo) GetAllSubs() ([]models.Subscription, error) {
	sqlQuery := `
		SELECT user_id, service_name, price,
		to_char(EXTRACT(MONTH FROM start_date), 'FM00') || '-' || EXTRACT(YEAR FROM start_date) as start_year,
		COALESCE((to_char(EXTRACT(MONTH FROM end_date), 'FM00') || '-' || EXTRACT(YEAR FROM end_date)),'') as end_year
		FROM subscriptions
	`
	rows, err := repo.db.Query(sqlQuery)
	var subscriptions []models.Subscription
	if err != nil {
		repo.log.Error(err.Error(), "SubsRepo GetAllSubs()")
		return subscriptions, err
	}
	for rows.Next() {
		subscription := models.Subscription{}
		err = rows.Scan(&subscription.UserId, &subscription.ServiceName, &subscription.Price,
			&subscription.StartDate, &subscription.EndDate,
		)
		if err != nil {
			return subscriptions, err
		}
		subscriptions = append(subscriptions, subscription)
	}
	return subscriptions, nil
}

func (repo *SubsRepo) GetSubsByUserId(userId string) ([]models.Subscription, error) {
	sqlQuery := `
		SELECT service_name, price,
		to_char(EXTRACT(MONTH FROM start_date), 'FM00') || '-' || EXTRACT(YEAR FROM start_date) as start_year,
		COALESCE((to_char(EXTRACT(MONTH FROM end_date), 'FM00') || '-' || EXTRACT(YEAR FROM end_date)),'') as end_year
		FROM subscriptions WHERE user_id = $1
	`
	rows, err := repo.db.Query(sqlQuery, userId)
	var subscriptions []models.Subscription
	if err != nil {
		repo.log.Error(err.Error(), "SubsRepo GetSubsByUserId(userId:"+userId+")")
		return subscriptions, err
	}
	for rows.Next() {
		subscription := models.Subscription{ UserId : userId}
		err = rows.Scan(&subscription.ServiceName, &subscription.Price,
			&subscription.StartDate, &subscription.EndDate,
		)
		if err != nil {
			return subscriptions, err
		}
		subscriptions = append(subscriptions, subscription)
	}
	return subscriptions, nil
}

func (repo *SubsRepo) GetSubsByServiceName(serviceName string) ([]models.Subscription, error) {
	sqlQuery := `
		SELECT user_id, price,
		to_char(EXTRACT(MONTH FROM start_date), 'FM00') || '-' || EXTRACT(YEAR FROM start_date) as start_year,
		COALESCE((to_char(EXTRACT(MONTH FROM end_date), 'FM00') || '-' || EXTRACT(YEAR FROM end_date)),'') as end_year
		FROM subscriptions WHERE service_name = $1
	`
	rows, err := repo.db.Query(sqlQuery, serviceName)
	var subscriptions []models.Subscription
	if err != nil {
		repo.log.Error(err.Error(), "SubsRepo GetSubsByServiceName(serviceName:"+serviceName+")")
		return subscriptions, err
	}
	for rows.Next() {
		subscription := models.Subscription{ ServiceName : serviceName}
		err = rows.Scan(&subscription.UserId, &subscription.Price,
			&subscription.StartDate, &subscription.EndDate,
		)
		if err != nil {
			return subscriptions, err
		}
		subscriptions = append(subscriptions, subscription)
	}
	return subscriptions, nil
}
func (repo *SubsRepo) UpdateSub(sub models.Subscription) error {
	var err error
	var result sql.Result
	sqlQuery := `
		UPDATE public.subscriptions
		SET price=$1, start_date=$2, end_date=$3
		WHERE user_id=$4 AND service_name=$5;
	`
	if (sub.EndDate == "") {
		result, err = repo.db.Exec(sqlQuery, sub.Price, sub.StartDate, nil, sub.UserId, sub.ServiceName)
	} else {
		result, err = repo.db.Exec(sqlQuery, sub.Price, sub.StartDate, sub.EndDate, sub.UserId, sub.ServiceName)
	}
	if err != nil {
		repo.log.Error(err.Error(), fmt.Sprintf("SubsRepo GetSubByPK(sub:%+v)",sub))
		if errors.Is(err, sql.ErrNoRows) {
			return apperrors.ErrNotFound
		}
		return &apperrors.RepoError{Operation: "GetSubByPK", Err: err}
	}
	count, _ := result.RowsAffected()
	if count != 1 {
		return apperrors.ErrNotFound
	}
	return nil
}

func (repo *SubsRepo) GetSubByPK(userId string, serviceName string) (models.Subscription, error) {
	sqlQuery := `
		SELECT user_id, service_name, price,
		to_char(EXTRACT(MONTH FROM start_date), 'FM00') || '-' || EXTRACT(YEAR FROM start_date) as start_year,
		COALESCE((to_char(EXTRACT(MONTH FROM end_date), 'FM00') || '-' || EXTRACT(YEAR FROM end_date)),'') as end_year
		FROM subscriptions WHERE user_id = $1 AND service_name = $2
	`
	row := repo.db.QueryRow(sqlQuery, userId, serviceName)
	sub := models.Subscription{}
	err := row.Scan(&sub.UserId, &sub.ServiceName, &sub.Price, &sub.StartDate, &sub.EndDate)
	if err != nil {
		repo.log.Error(err.Error(), "SubsRepo GetSubByPK(userId:"+userId+", serviceName:"+serviceName+")")
		if errors.Is(err, sql.ErrNoRows) {
			return models.Subscription{}, apperrors.ErrNotFound
		}
		return models.Subscription{}, &apperrors.RepoError{Operation: "GetSubByPK", Err: err}
	}
	return sub, nil
}

func (repo *SubsRepo) CreateSub(sub models.Subscription) error {
	var err error
	sqlQuery := `
		INSERT INTO public.subscriptions(
		user_id, service_name, price, start_date, end_date)
		VALUES  ($1,$2, $3, $4, $5);
	`
	if (sub.EndDate == "") {
		_, err = repo.db.Exec(sqlQuery, sub.UserId, sub.ServiceName, sub.Price, sub.StartDate, nil)
	} else {
		_, err = repo.db.Exec(sqlQuery, sub.UserId, sub.ServiceName, sub.Price, sub.StartDate, sub.EndDate)
	}
	if err != nil {
		repo.log.Error(err.Error(), fmt.Sprintf("SubsRepo GetSubByPK(sub:%+v)",sub))
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23505" {
				return apperrors.ErrConflict
			}
		}
		return &apperrors.RepoError{Operation: "CreateSub", Err: err}
	}
	return nil
}

func (repo *SubsRepo) DeleteSubByPK(userId string, serviceName string) error{
	sqlQuery := `
		DELETE FROM public.subscriptions
		WHERE user_id=$1 AND service_name=$2;
	`
	_, err := repo.db.Exec(sqlQuery, userId, serviceName)
	if err != nil {
		repo.log.Error(err.Error(), "SubsRepo DeleteSubByPK(userId:"+userId+", serviceName:"+serviceName+")")
		return &apperrors.RepoError{Operation: "DeleteSubByPK", Err: err}
	}
	return nil
}

func (repo *SubsRepo) GetSubs(userId string, serviceName string, startDate string, endDate string) ([]models.Subscription, error) {
	var args []any
	var wheres []string
	index := 1
	sqlQuery := `
		SELECT user_id, service_name, price,
		to_char(EXTRACT(MONTH FROM start_date), 'FM00') || '-' || EXTRACT(YEAR FROM start_date) as start_year,
		COALESCE((to_char(EXTRACT(MONTH FROM end_date), 'FM00') || '-' || EXTRACT(YEAR FROM end_date)),'') as end_year
		FROM subscriptions
	`
	if (userId != "") {
		wheres = append(wheres, "user_id = $"+strconv.Itoa(index))
		args = append(args, userId)
		index++
	}
	if (serviceName != "") {
		wheres = append(wheres, "service_name = $"+strconv.Itoa(index))
		args = append(args, serviceName)
		index++
	}
	if (startDate != "") {
		wheres = append(wheres, "start_date >= $"+strconv.Itoa(index))
		args = append(args, startDate)
		index++
	}
	if (endDate != "") {
		wheres = append(wheres, "end_date <= $"+strconv.Itoa(index))
		args = append(args, endDate)
		index++
	}
	if len(wheres) > 0 {
		sqlQuery += " WHERE " + strings.Join(wheres, " AND ")
	}
	rows, err := repo.db.Query(sqlQuery, args...)
	var subscriptions []models.Subscription
	if err != nil {
		repo.log.Error(err.Error(), "SubsRepo GetSubs(userId:"+userId+", serviceName:"+serviceName+", startDate:"+startDate+", endDate:"+endDate+")")
		return subscriptions, &apperrors.RepoError{Operation: "GetSubs", Err: err}
	}
	for rows.Next() {
		subscription := models.Subscription{}
		err = rows.Scan(&subscription.UserId, &subscription.ServiceName, &subscription.Price,
			&subscription.StartDate, &subscription.EndDate,
		)
		if err != nil {
			return subscriptions, &apperrors.RepoError{Operation: "GetSubs", Err: err}
		}
		subscriptions = append(subscriptions, subscription)
	}
	return subscriptions, nil
}


// func (repo *SubsRepo) GetSubsByUserId(userId string) ([]models.Subscription, error) {
// 	var subscriptions []models.Subscription
// 	return subscriptions, nil
// }
// func (repo *SubsRepo) GetSubsByServiceName(userId string) ([]models.Subscription, error) {
// 	var subscriptions []models.Subscription
// 	return subscriptions, nil
// }
