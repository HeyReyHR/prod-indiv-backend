package user

import "context"

func (s *service) DeleteUser(ctx context.Context, id string) error {
	err := s.repository.DeleteUser(ctx, id)
	if err != nil {
		return err
	}

	return nil
}
