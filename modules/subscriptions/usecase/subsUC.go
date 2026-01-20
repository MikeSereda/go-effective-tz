package usecase

import (
	"mikesereda/go-gin/modules/apperrors"
	"mikesereda/go-gin/modules/subscriptions/models"
	"time"
)

func (uc *SubsUC) GetAllSubs() ([]models.Subscription, error) {
	return uc.subsRepo.GetAllSubs()
}
func (uc *SubsUC) PostSub(sub models.Subscription) error {
	newSub, err := subConvertToDb(sub)
	if err == nil {
		return uc.subsRepo.CreateSub(newSub);
	}
	uc.log.Error(err.Error(), "SubsUC PatchSub")
	return err
}
func (uc *SubsUC) PatchSub(sub models.Subscription) error {
	newSub, err := subConvertToDb(sub)
	if err == nil {
		return uc.subsRepo.UpdateSub(newSub);
	}
	uc.log.Error(err.Error(), "SubsUC PostSub")
	return err
}
func (uc *SubsUC) DeleteSubByPK(userId string, serviceName string) error {
	return uc.subsRepo.DeleteSubByPK(userId, serviceName)
}
func (uc *SubsUC) GetSubsTotalCost(userId string, serviceName string, startDate string, endDate string) (int, error) {
	subs, err := uc.GetSubs(userId, serviceName, startDate, endDate)
	cost := 0
	for _, v := range subs {
		cost += v.Price
	}
	return cost, err
}
func (uc *SubsUC) GetSubs(userId string, serviceName string, startDate string, endDate string) ([]models.Subscription, error) {
	startDate, err := dateConvertToDb(startDate)
	if err != nil {
		uc.log.Error(err.Error(), "SubsUC GetSubs")
		return nil, apperrors.ErrInvalidRequest
	}
	endDate, err = dateConvertToDb(endDate)
	if err != nil {
		uc.log.Error(err.Error(), "SubsUC GetSubs")
		return nil, apperrors.ErrInvalidRequest
	}
	return uc.subsRepo.GetSubs(userId, serviceName, startDate, endDate)
}
func (uc *SubsUC) GetSubByPK(userId string, serviceName string) (models.Subscription, error)  {
	return uc.subsRepo.GetSubByPK(userId, serviceName);
}


func subConvertToDb(sub models.Subscription) (models.Subscription, error){
	date, err := dateConvertToDb(sub.StartDate)
	if err != nil || date == "" {
		return models.Subscription{}, apperrors.ErrInvalidRequest
	}
	sub.StartDate = date
	date, err = dateConvertToDb(sub.EndDate)
	if err != nil {
		return models.Subscription{}, apperrors.ErrInvalidRequest
	}
	sub.EndDate = date
	return sub, nil
}

func dateConvertToDb(serviceDate string) (string, error) {
	if len(serviceDate) > 0 {
		date, err := time.Parse("01-2006", serviceDate)
		if err != nil {
			
			return "", err
		}
		return date.Format("2006-01-02"), nil
	}
	return "", nil
}