package configs

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type SignupPolicy struct {
	DisposableDomains        map[string]struct{}
	Attempts                 int64
	FailureLimit             int64
	LoginFailureLimit        int64
	VerificationFailureLimit int64
	FailureWindow            time.Duration
	Cooldown                 time.Duration
}

func LoadSignupPolicy() (SignupPolicy, error) {
	policy := SignupPolicy{DisposableDomains: make(map[string]struct{}), Attempts: 20, FailureLimit: 5, LoginFailureLimit: 5, VerificationFailureLimit: 10, FailureWindow: 10 * time.Minute, Cooldown: 2 * time.Minute}
	if value := os.Getenv("SIGNUP_ATTEMPTS_PER_MINUTE"); value != "" {
		n, err := strconv.ParseInt(value, 10, 64)
		if err != nil || n < 1 {
			return policy, fmt.Errorf("invalid SIGNUP_ATTEMPTS_PER_MINUTE")
		}
		policy.Attempts = n
	}
	if value := os.Getenv("SIGNUP_FAILURE_LIMIT"); value != "" {
		n, err := strconv.ParseInt(value, 10, 64)
		if err != nil || n < 1 {
			return policy, fmt.Errorf("invalid SIGNUP_FAILURE_LIMIT")
		}
		policy.FailureLimit = n
	}
	if value := os.Getenv("LOGIN_CHALLENGE_FAILURE_LIMIT"); value != "" {
		n, err := strconv.ParseInt(value, 10, 64)
		if err != nil || n < 1 {
			return policy, fmt.Errorf("invalid LOGIN_CHALLENGE_FAILURE_LIMIT")
		}
		policy.LoginFailureLimit = n
	}
	if value := os.Getenv("VERIFICATION_FAILURE_LIMIT"); value != "" {
		n, err := strconv.ParseInt(value, 10, 64)
		if err != nil || n < 1 {
			return policy, fmt.Errorf("invalid VERIFICATION_FAILURE_LIMIT")
		}
		policy.VerificationFailureLimit = n
	}
	for name, target := range map[string]*time.Duration{
		"SIGNUP_FAILURE_WINDOW": &policy.FailureWindow, "SIGNUP_COOLDOWN": &policy.Cooldown,
	} {
		if value := os.Getenv(name); value != "" {
			duration, err := time.ParseDuration(value)
			if err != nil || duration < time.Second {
				return policy, fmt.Errorf("invalid %s", name)
			}
			*target = duration
		}
	}
	path := os.Getenv("SIGNUP_DISPOSABLE_DOMAINS_FILE")
	if path == "" && os.Getenv("SIGNUP_DISPOSABLE_POLICY") != "allow" {
		return policy, fmt.Errorf("SIGNUP_DISPOSABLE_DOMAINS_FILE is required unless SIGNUP_DISPOSABLE_POLICY=allow")
	}
	if path != "" {
		file, err := os.Open(path)
		if err != nil {
			return policy, err
		}
		defer func() { _ = file.Close() }()
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			domain := strings.ToLower(strings.TrimSpace(scanner.Text()))
			if domain != "" && !strings.HasPrefix(domain, "#") {
				policy.DisposableDomains[domain] = struct{}{}
			}
		}
		if err := scanner.Err(); err != nil {
			return policy, err
		}
		if len(policy.DisposableDomains) == 0 {
			return policy, fmt.Errorf("signup domain policy is empty")
		}
	}
	return policy, nil
}
