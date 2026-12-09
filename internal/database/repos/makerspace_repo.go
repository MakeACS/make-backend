package repos

import (
	"context"
	"database/sql"
	"make-backend/internal/database/models"
)

type MakerspaceRepository interface {
	GetMakerspaceById(ctx context.Context, id int) (*models.Makerspace, error)
	GetMakerspaces(ctx context.Context) ([]*models.Makerspace, error)
	CreateMakerspace(ctx context.Context, name string, hidden bool) (int, error)
	DeleteMakerspace(ctx context.Context, id int) (bool, error)

	GetDefaultHours(ctx context.Context, makerspace_id int) ([]*models.DefaultHours, error)
}

type MakerspaceRepo struct {
	DB *sql.DB
}

func (r *MakerspaceRepo) GetMakerspaceById(ctx context.Context, id int) (*models.Makerspace, error) {
	var makerspace_result models.Makerspace

	query := `SELECT
		id,
		name,
		subtitle,
		description,
		docs_url,
		image_id,
		hidden,
		timezone,
		management_agroup_id,
		staff_agroup_id
		FROM makerspaces where makerspaces.id = $1
	`

	err := r.DB.QueryRowContext(ctx, query, id).Scan(
		&makerspace_result.Id,
		&makerspace_result.Name,
		&makerspace_result.Subtitle,
		&makerspace_result.Description,
		&makerspace_result.DocsUrl,
		&makerspace_result.ImageId,
		&makerspace_result.Hidden,
		&makerspace_result.Timezone,
		&makerspace_result.ManagementAgroupId,
		&makerspace_result.StaffAgroupId,
	)

	if err != nil {
		return nil, err
	}

	return &makerspace_result, nil
}

func (r *MakerspaceRepo) GetMakerspaces(ctx context.Context) ([]*models.Makerspace, error) {
	query := `SELECT
		id,
		name,
		subtitle,
		description,
		docs_url,
		image_id,
		hidden,
		timezone,
		management_agroup_id,
		staff_agroup_id
		FROM makerspaces
	`

	rows, err := r.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var makerspaces []*models.Makerspace
	for rows.Next() {
		var makerspace models.Makerspace

		err := rows.Scan(
			&makerspace.Id,
			&makerspace.Name,
			&makerspace.Subtitle,
			&makerspace.Description,
			&makerspace.DocsUrl,
			&makerspace.ImageId,
			&makerspace.Hidden,
			&makerspace.Timezone,
			&makerspace.ManagementAgroupId,
			&makerspace.StaffAgroupId,
		)

		if err != nil {
			return nil, err
		}

		makerspaces = append(makerspaces, &makerspace)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return makerspaces, nil
}

func (r *MakerspaceRepo) CreateMakerspace(ctx context.Context, name string, hidden bool) (int, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var mid_result int
	var manager_agroup_id_result, staff_agroup_id_result int

	query1 := `INSERT INTO anonymous_groups DEFAULT VALUES RETURNING id`
	err = tx.QueryRowContext(ctx, query1).Scan(&manager_agroup_id_result)
	if err != nil {
		return 0, err
	}

	err = tx.QueryRowContext(ctx, query1).Scan(&staff_agroup_id_result)
	if err != nil {
		return 0, err
	}

	query2 := `INSERT INTO makerspaces (name, hidden, management_agroup_id, staff_agroup_id) VALUES ($1, $2, $3, $4) RETURNING id`

	err = tx.QueryRowContext(ctx, query2, name, hidden, manager_agroup_id_result, staff_agroup_id_result).Scan(&mid_result)
	if err != nil {
		return 0, err
	}

	if err = tx.Commit(); err != nil {
		return 0, err
	}

	return mid_result, nil
}

func (r *MakerspaceRepo) DeleteMakerspace(ctx context.Context, id int) (bool, error) {
	query := `DELETE FROM makerspaces WHERE id = $1`

	_, err := r.DB.ExecContext(ctx, query, id)
	if err != nil {
		return false, err
	}

	return true, nil
}

func (r *MakerspaceRepo) GetManagers(ctx context.Context, makerspace_id int) ([]*models.User, error) {
	query := `SELECT
		users.id,
		users.email,
		users.full_name,
		users.preferred_name,
		users.pronouns,
		users.join_date,
		users.setup_complete,
		users.archived,
		users.notes,
		users.force_archive
		FROM users JOIN managers ON users.id = managers.user_id
		WHERE managers.makerspace_id = $1
	`

	rows, err := r.DB.QueryContext(ctx, query, makerspace_id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*models.User
	for rows.Next() {
		var user models.User

		err := rows.Scan(
			&user.Id,
			&user.Email,
			&user.FullName,
			&user.PreferredName,
			&user.Pronouns,
			&user.JoinDate,
			&user.SetupComplete,
			&user.Archived,
			&user.Notes,
			&user.ForceArchive,
		)
		if err != nil {
			return nil, err
		}

		users = append(users, &user)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

func (r *MakerspaceRepo) GetDefaultHours(ctx context.Context, makerspace_id int) ([]*models.DefaultHours, error) {
	query := `SELECT
		makerspace_id,
		day_of_week,
		open_time,
		close_time,
		closed
		FROM default_hours WHERE makerspace_id = $1 ORDER BY day_of_week ASC
	`

	rows, err := r.DB.QueryContext(ctx, query, makerspace_id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var default_hours []*models.DefaultHours
	for rows.Next() {
		var default_hour models.DefaultHours

		err := rows.Scan(
			&default_hour.MakerspaceId,
			&default_hour.DayOfWeek,
			&default_hour.OpenTime,
			&default_hour.CloseTime,
			&default_hour.Closed,
		)

		if err != nil {
			return nil, err
		}

		default_hours = append(default_hours, &default_hour)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return default_hours, nil

}
