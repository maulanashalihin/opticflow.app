package services

import (
	"fmt"
	"sort"

	"github.com/maulanashalihin/laju-go/app/models"
	"github.com/maulanashalihin/laju-go/app/repositories"
)

type ReminderService struct {
	tenantDBMgr *TenantDBManager
}

func NewReminderService(tenantDBMgr *TenantDBManager) *ReminderService {
	return &ReminderService{
		tenantDBMgr: tenantDBMgr,
	}
}

func (s *ReminderService) getRepo(tenantSlug string) (*repositories.ReminderRepository, error) {
	db, err := s.tenantDBMgr.GetDB(tenantSlug)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant DB: %w", err)
	}
	return repositories.NewReminderRepository(db), nil
}

// GetReminders returns all reminders based on filter options
func (s *ReminderService) GetReminders(tenantSlug string, filter models.ReminderFilter) ([]models.ReminderListItem, error) {
	repo, err := s.getRepo(tenantSlug)
	if err != nil {
		return nil, err
	}

	var allReminders []models.ReminderListItem

	// Get reminders based on filter type
	switch filter.Type {
	case "contact_lens":
		reminders, err := repo.GetContactLensReminders()
		if err != nil {
			return nil, err
		}
		allReminders = append(allReminders, reminders...)
	case "prescription":
		reminders, err := repo.GetPrescriptionReminders()
		if err != nil {
			return nil, err
		}
		allReminders = append(allReminders, reminders...)
	case "warranty":
		reminders, err := repo.GetWarrantyReminders()
		if err != nil {
			return nil, err
		}
		allReminders = append(allReminders, reminders...)
	case "dp_reminder":
		reminders, err := repo.GetDpReminders()
		if err != nil {
			return nil, err
		}
		allReminders = append(allReminders, reminders...)
	default:
		// Get all reminders
		contactLens, err := repo.GetContactLensReminders()
		if err != nil {
			return nil, err
		}
		allReminders = append(allReminders, contactLens...)

		prescription, err := repo.GetPrescriptionReminders()
		if err != nil {
			return nil, err
		}
		allReminders = append(allReminders, prescription...)

		warranty, err := repo.GetWarrantyReminders()
		if err != nil {
			return nil, err
		}
		allReminders = append(allReminders, warranty...)

		dpReminder, err := repo.GetDpReminders()
		if err != nil {
			return nil, err
		}
		allReminders = append(allReminders, dpReminder...)
	}

	// Filter out past reminders if not requested
	if !filter.IncludePast {
		filtered := make([]models.ReminderListItem, 0, len(allReminders))
		for _, r := range allReminders {
			if !r.IsOverdue {
				filtered = append(filtered, r)
			}
		}
		allReminders = filtered
	}

	// Sort reminders
	s.sortReminders(allReminders, filter.SortBy, filter.SortOrder)

	return allReminders, nil
}

func (s *ReminderService) sortReminders(reminders []models.ReminderListItem, sortBy, sortOrder string) {
	switch sortBy {
	case "due_date":
		if sortOrder == "desc" {
			sort.Slice(reminders, func(i, j int) bool {
				return reminders[i].DueDate.After(reminders[j].DueDate)
			})
		} else {
			sort.Slice(reminders, func(i, j int) bool {
				return reminders[i].DueDate.Before(reminders[j].DueDate)
			})
		}
	case "customer_name":
		if sortOrder == "desc" {
			sort.Slice(reminders, func(i, j int) bool {
				return reminders[i].CustomerName > reminders[j].CustomerName
			})
		} else {
			sort.Slice(reminders, func(i, j int) bool {
				return reminders[i].CustomerName < reminders[j].CustomerName
			})
		}
	default:
		// Default: sort by due_date ascending (urgent first)
		sort.Slice(reminders, func(i, j int) bool {
			return reminders[i].DaysUntilDue < reminders[j].DaysUntilDue
		})
	}
}
