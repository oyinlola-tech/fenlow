package billing

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"

	appErrors "fenlow/backend/internal/errors"
)

const countryCodes = "AD AE AF AG AI AL AM AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BJ BL BM BN BO BQ BR BS BT BV BW BY BZ CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE EG EH ER ES ET FI FJ FK FM FO FR GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR SS ST SV SX SY SZ TC TD TF TG TH TJ TK TL TM TN TO TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS YE YT ZA ZM ZW"

func CurrencyForCountry(country string) (string, error) {
	country = strings.ToUpper(strings.TrimSpace(country))
	for _, code := range strings.Fields(countryCodes) {
		if country == code {
			if code == "NG" {
				return "NGN", nil
			}
			return "USD", nil
		}
	}
	return "", appErrors.ErrInvalid
}

func Price(ctx context.Context, tx pgx.Tx, settings Settings, currency string) (Settings, error) {
	var rate *int64
	if currency != "USD" && currency != "NGN" {
		return settings, appErrors.ErrInvalid
	}
	if err := tx.QueryRow(ctx, "SELECT rate_minor_per_gb FROM billing_prices WHERE currency=$1 FOR SHARE", currency).Scan(&rate); err != nil {
		return settings, err
	}
	if rate == nil || *rate <= 0 {
		return settings, appErrors.ErrUnavailable
	}
	settings.Currency, settings.RateMinorPerGB = currency, *rate
	var err error
	settings.FixedPriceMinor, err = Cost(settings.FixedBytes, *rate)
	if err != nil {
		return settings, err
	}
	settings.MonthlyCapMinor, err = Cost(settings.PaygMaxBytes, *rate)
	return settings, err
}
