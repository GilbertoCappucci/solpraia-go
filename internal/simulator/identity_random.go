package simulator

import (
	"fmt"
	"math/rand"
	"strings"
)

func buildRandomIdentity(rng *rand.Rand, cat *Catalog, password string) (Identity, Contact, Credentials) {
	given := pick(rng, cat.Pools.GivenNames, "Alex")
	family := pick(rng, cat.Pools.FamilyNames, "Silva")
	display := pick(rng, cat.Pools.OwnerDisplayNames, given+" "+family)
	if !strings.Contains(display, given) {
		display = given + " " + family
	}

	domain := cat.Template.Meta.EmailDomain
	if mode := cat.Template.Identity.Random.EmailDomain; strings.TrimSpace(mode) != "" {
		domain = strings.TrimSpace(mode)
	}
	slug := fmt.Sprintf("%s.%s.%d", slugASCII(given), slugASCII(family), rng.Intn(9000)+1000)
	email := strings.ToLower(slug) + "@" + domain

	ddd := pick(rng, cat.Pools.BrazilMobileDDD, "11")
	local := fmt.Sprintf("9%08d", rng.Intn(100_000_000))
	phoneE164 := "+55" + ddd + local
	phoneDisplay := fmt.Sprintf("+55 %s %s-%s", ddd, local[:5], local[5:])

	pw := strings.TrimSpace(password)
	if pw == "" {
		pw = randomPassword(rng, cat.Template.Random.PasswordLength)
	}

	return Identity{
			DisplayName: display,
			GivenName:   given,
			FamilyName:  family,
			Nickname:    pick(rng, cat.Pools.Nicknames, "praia"),
		},
		Contact{PhoneDisplay: phoneDisplay, PhoneE164: phoneE164},
		Credentials{Email: email, Password: pw, PasswordConfirmation: pw}
}