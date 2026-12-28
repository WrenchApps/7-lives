package domain

type Authorization struct{ State, Nonce, Verifier string }
type Identity struct{ Issuer, Subject, Email string }
