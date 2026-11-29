package auth

import (
	"context"
	"errors"
	"strings"

	"legnaris/backend/internal/user"
	"legnaris/backend/shared/apperr"
	"legnaris/backend/shared/logger"
)

type RequestPasswordResetCommand struct {
	Email string `json:"email"`
}

type ResetPasswordCommand struct {
	Email       string `json:"email"`
	Code        string `json:"code"`
	NewPassword string `json:"new_password"`
}

func (s *ServiceImpl) RequestPasswordReset(ctx context.Context, cmd RequestPasswordResetCommand) error {
	email, err := user.CanonicalEmail(cmd.Email)
	if err != nil {
		return apperr.NewError(apperr.CodeInvalidRequest, MsgInvalidEmail, err)
	}
	s.spendPasswordWork("")

	account, err := s.users.FetchByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, user.ErrUserNotFound) {
			return nil
		}
		return apperr.NewError(apperr.CodeInternal, MsgInternal, err)
	}
	if account.IsDeleting() || account.EmailVerifiedAt == nil {
		return nil
	}

	if _, err := s.startChallenge(ctx, account.ID, account.Email, PurposePasswordReset); err != nil {
		s.log.Warn(ctx, "password reset challenge not issued",
			logger.Attribute{Key: attrUserID, Value: account.ID},
			logger.Attribute{Key: attrError, Value: err.Error()},
		)
	}
	return nil
}

func (s *ServiceImpl) ResetPassword(ctx context.Context, cmd ResetPasswordCommand) (*Session, error) {
	if err := validateResetPasswordCommand(cmd); err != nil {
		return nil, err
	}
	claimed, err := s.consumePasswordReset(ctx, cmd)
	if err != nil {
		return nil, err
	}
	return s.commitPasswordReset(ctx, claimed, cmd.NewPassword)
}

func validateResetPasswordCommand(cmd ResetPasswordCommand) error {
	if strings.TrimSpace(cmd.Email) == "" {
		return apperr.NewError(apperr.CodeInvalidRequest, MsgInvalidEmail, nil)
	}
	if cmd.Code == "" {
		return apperr.NewError(apperr.CodeInvalidRequest, MsgCodeRequired, nil)
	}
	if len(cmd.NewPassword) < minPasswordLength {
		return apperr.NewError(apperr.CodeInvalidRequest, MsgPasswordTooShort, nil)
	}
	if len(cmd.NewPassword) > maxPasswordLength {
		return apperr.NewError(apperr.CodeInvalidRequest, MsgPasswordTooLong, nil)
	}
	return nil
}

func (s *ServiceImpl) consumePasswordReset(ctx context.Context, cmd ResetPasswordCommand) (*Challenge, error) {
	email, err := user.CanonicalEmail(cmd.Email)
	if err != nil {
		s.spendPasswordWork(cmd.NewPassword)
		return nil, s.invalidCode(ResultUnknown)
	}
	account, err := s.users.FetchByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, user.ErrUserNotFound) {
			s.spendPasswordWork(cmd.NewPassword)
			return nil, s.invalidCode(ResultUnknown)
		}
		return nil, apperr.NewError(apperr.CodeInternal, MsgInternal, err)
	}
	if account.IsDeleting() {
		return nil, s.invalidCredentials(ctx, "account deleting")
	}
	if account.EmailVerifiedAt == nil {
		return nil, s.invalidCode(ResultUnknown)
	}

	active, err := s.challenge.Repository.FetchActive(ctx, account.ID, PurposePasswordReset)
	if err != nil {
		if errors.Is(err, ErrChallengeNotFound) {
			return nil, s.invalidCode(ResultUnknown)
		}
		return nil, apperr.NewError(apperr.CodeInternal, MsgInternal, err)
	}
	return s.consumeChallenge(ctx, active.ID, cmd.Code, func(row *Challenge) bool {
		return row.Purpose == PurposePasswordReset
	})
}

func (s *ServiceImpl) commitPasswordReset(ctx context.Context, claimed *Challenge, newPassword string) (*Session, error) {
	hashed, err := s.hasher.Hash(newPassword)
	if err != nil {
		return nil, apperr.NewError(apperr.CodeInternal, MsgInternal, err)
	}
	now := s.clock.Now()
	if err := s.users.UpdatePasswordHash(ctx, claimed.UserID, hashed, now); err != nil {
		return nil, apperr.NewError(apperr.CodeInternal, MsgInternal, err)
	}
	if err := s.refreshTokens.RevokeAllForUser(ctx, claimed.UserID); err != nil {
		return nil, apperr.NewError(apperr.CodeInternal, MsgInternal, err)
	}

	session, err := s.signIn(ctx, claimed.UserID)
	if err != nil {
		return nil, err
	}
	s.challenge.Observer.ChallengeVerified(ResultVerified)
	s.log.Info(ctx, "password reset completed",
		logger.Attribute{Key: attrUserID, Value: claimed.UserID},
		logger.Attribute{Key: attrChallengeID, Value: claimed.ID},
	)
	return session, nil
}
