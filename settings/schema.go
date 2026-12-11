//go:build !minimal

package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	settingsschema "github.com/AviaryDevs/solovey-backend/settings/schema"
	settingsvalidation "github.com/AviaryDevs/solovey-backend/settings/validation"
)

const (
	paidSubSettingsPage  = "paid_sub"
	paidSubBotGroup      = "paid_sub_bot"
	paidSubAutoregGroup  = "paid_sub_autoreg"
	paidSubPaymentsGroup = "paid_sub_payments"
	paidSubMessagesGroup = "paid_sub_messages"
	paidSubInternalPage  = "internal"
	paidSubInternalGroup = "internal"
)

// Fields describes the settings registered by the Panel.
func Fields() []settingsschema.Field {
	return []settingsschema.Field{
		{Key: EnabledKey, Page: paidSubSettingsPage, Group: paidSubBotGroup, Type: settingsschema.FieldTypeBool, LabelKey: "paidSub.bot.enable", Order: 10},
		{Key: BotTokenKey, Page: paidSubSettingsPage, Group: paidSubBotGroup, Type: settingsschema.FieldTypeSecret, LabelKey: "paidSub.bot.token", Order: 20},
		{Key: BotPollSecondsKey, Page: paidSubSettingsPage, Group: paidSubBotGroup, Type: settingsschema.FieldTypeInt, LabelKey: "paidSub.bot.pollTimeout", Min: intPtr(1), Order: 30},
		{Key: TransportModeKey, Page: paidSubSettingsPage, Group: paidSubBotGroup, Type: settingsschema.FieldTypeEnum, LabelKey: "paidSub.bot.transport", Options: []string{"proxy", "outbound"}, Order: 40},
		{Key: ProxyURLKey, Page: paidSubSettingsPage, Group: paidSubBotGroup, Type: settingsschema.FieldTypeSecret, LabelKey: "paidSub.bot.proxyUrl", Advanced: true, Order: 50},
		{Key: ProxyUsernameKey, Page: paidSubSettingsPage, Group: paidSubBotGroup, Type: settingsschema.FieldTypeSecret, LabelKey: "paidSub.bot.proxyUser", Advanced: true, Order: 60},
		{Key: ProxyPasswordKey, Page: paidSubSettingsPage, Group: paidSubBotGroup, Type: settingsschema.FieldTypeSecret, LabelKey: "paidSub.bot.proxyPass", Advanced: true, Order: 70},
		{Key: OutboundTagKey, Page: paidSubSettingsPage, Group: paidSubBotGroup, Type: settingsschema.FieldTypeString, LabelKey: "paidSub.bot.outbound", Order: 80},
		{Key: UpdateOffsetKey, Page: paidSubInternalPage, Group: paidSubInternalGroup, Type: settingsschema.FieldTypeInt, LabelKey: "paidSub.bot.updateOffset", Order: 90},

		{Key: AutoRegisterKey, Page: paidSubSettingsPage, Group: paidSubAutoregGroup, Type: settingsschema.FieldTypeBool, LabelKey: "paidSub.autoreg.enable", Order: 10},
		{Key: AutoInboundsKey, Page: paidSubSettingsPage, Group: paidSubAutoregGroup, Type: settingsschema.FieldTypeJSON, LabelKey: "paidSub.autoreg.inbounds", Order: 20},
		{Key: TrialDaysKey, Page: paidSubSettingsPage, Group: paidSubAutoregGroup, Type: settingsschema.FieldTypeInt, LabelKey: "paidSub.autoreg.trialDays", Min: intPtr(0), Order: 30},
		{Key: TrialVolumeGBKey, Page: paidSubSettingsPage, Group: paidSubAutoregGroup, Type: settingsschema.FieldTypeInt, LabelKey: "paidSub.autoreg.trialVolume", Min: intPtr(0), Order: 40},
		{Key: MaxClientsKey, Page: paidSubSettingsPage, Group: paidSubAutoregGroup, Type: settingsschema.FieldTypeInt, LabelKey: "paidSub.autoreg.maxClients", Min: intPtr(1), Order: 50},
		{Key: StartRateLimitPerMinKey, Page: paidSubSettingsPage, Group: paidSubAutoregGroup, Type: settingsschema.FieldTypeInt, LabelKey: "paidSub.autoreg.rateLimit", Min: intPtr(0), Order: 60},

		{Key: CurrencyKey, Page: paidSubSettingsPage, Group: paidSubPaymentsGroup, Type: settingsschema.FieldTypeString, LabelKey: "paidSub.payments.currency", Order: 10},
		{Key: StarsEnabledKey, Page: paidSubSettingsPage, Group: paidSubPaymentsGroup, Type: settingsschema.FieldTypeBool, LabelKey: "paidSub.payments.stars", Order: 20},
		{Key: YooKassaEnabledKey, Page: paidSubSettingsPage, Group: paidSubPaymentsGroup, Type: settingsschema.FieldTypeBool, LabelKey: "paidSub.payments.yookassa", Order: 30},
		{Key: YooKassaTokenKey, Page: paidSubSettingsPage, Group: paidSubPaymentsGroup, Type: settingsschema.FieldTypeSecret, LabelKey: "paidSub.payments.yookassaToken", Order: 40},
		{Key: StripeEnabledKey, Page: paidSubSettingsPage, Group: paidSubPaymentsGroup, Type: settingsschema.FieldTypeBool, LabelKey: "paidSub.payments.stripe", Order: 50},
		{Key: StripeTokenKey, Page: paidSubSettingsPage, Group: paidSubPaymentsGroup, Type: settingsschema.FieldTypeSecret, LabelKey: "paidSub.payments.stripeToken", Order: 60},
		{Key: PayMasterEnabledKey, Page: paidSubSettingsPage, Group: paidSubPaymentsGroup, Type: settingsschema.FieldTypeBool, LabelKey: "paidSub.payments.paymaster", Order: 70},
		{Key: PayMasterTokenKey, Page: paidSubSettingsPage, Group: paidSubPaymentsGroup, Type: settingsschema.FieldTypeSecret, LabelKey: "paidSub.payments.paymasterToken", Order: 80},
		{Key: CryptoBotEnabledKey, Page: paidSubSettingsPage, Group: paidSubPaymentsGroup, Type: settingsschema.FieldTypeBool, LabelKey: "paidSub.payments.crypto", Order: 90},
		{Key: CryptoBotTokenKey, Page: paidSubSettingsPage, Group: paidSubPaymentsGroup, Type: settingsschema.FieldTypeSecret, LabelKey: "paidSub.payments.cryptoToken", Order: 100},
		{Key: ExternalEnabledKey, Page: paidSubSettingsPage, Group: paidSubPaymentsGroup, Type: settingsschema.FieldTypeBool, LabelKey: "paidSub.payments.external", Order: 110},
		{Key: ExternalURLTemplateKey, Page: paidSubSettingsPage, Group: paidSubPaymentsGroup, Type: settingsschema.FieldTypeString, LabelKey: "paidSub.payments.externalTemplate", Order: 120},
		{Key: OrderTTLMinutesKey, Page: paidSubSettingsPage, Group: paidSubPaymentsGroup, Type: settingsschema.FieldTypeInt, LabelKey: "paidSub.payments.orderTtl", Min: intPtr(1), Order: 130},
		{Key: RefundRevokeKey, Page: paidSubSettingsPage, Group: paidSubPaymentsGroup, Type: settingsschema.FieldTypeBool, LabelKey: "paidSub.refund.revoke", Advanced: true, Order: 140},

		{Key: GreetingKey, Page: paidSubSettingsPage, Group: paidSubMessagesGroup, Type: settingsschema.FieldTypeText, LabelKey: "paidSub.messages.greetingLabel", Order: 10},
	}
}

// Validate checks the Paid settings submitted through the Panel.
func Validate(key string, value string, storedSecretMarker string) error {
	if _, ok := BooleanKeys()[key]; ok {
		if _, err := strconv.ParseBool(value); err != nil {
			return fmt.Errorf("invalid boolean setting:  %s", key)
		}
		return nil
	}
	switch key {
	case BotPollSecondsKey:
		if err := settingsvalidation.ValidateIntRange(key, value, 1, 50); err != nil {
			return err
		}
	case TrialDaysKey:
		if err := settingsvalidation.ValidateIntRange(key, value, 0, 3650); err != nil {
			return err
		}
	case TrialVolumeGBKey:
		if err := settingsvalidation.ValidateIntRange(key, value, 0, 1048576); err != nil {
			return err
		}
	case MaxClientsKey:
		if err := settingsvalidation.ValidateIntRange(key, value, 1, 10000000); err != nil {
			return err
		}
	case StartRateLimitPerMinKey:
		if err := settingsvalidation.ValidateIntRange(key, value, 0, 1000); err != nil {
			return err
		}
	case OrderTTLMinutesKey:
		if err := settingsvalidation.ValidateIntRange(key, value, 1, 1440); err != nil {
			return err
		}
	case AutoInboundsKey:
		if value != "" {
			var ids []uint
			if err := json.Unmarshal([]byte(value), &ids); err != nil {
				return errors.New("paidSubAutoInbounds must be a JSON array of inbound ids")
			}
		}
	case CurrencyKey:
		v := strings.ToUpper(strings.TrimSpace(value))
		if len(v) != 3 {
			return errors.New("paidSubCurrency must be a 3-letter code")
		}
	case ExternalURLTemplateKey:
		if value != "" {
			if len(value) > 2048 {
				return errors.New("paidSubExternalUrlTemplate is too long")
			}
			if !strings.HasPrefix(value, "https://") {
				return errors.New("paidSubExternalUrlTemplate must start with https://")
			}
			if strings.ContainsAny(value, " \t\r\n#") {
				return errors.New("paidSubExternalUrlTemplate must not contain spaces or a fragment")
			}
		}
	case TransportModeKey:
		if err := settingsvalidation.ValidateTransportMode(value); err != nil {
			return err
		}
	case OutboundTagKey:
		if len(value) > 256 {
			return errors.New("paidSubOutboundTag is too long")
		}
	case GreetingKey:
		if len([]rune(value)) > 4096 {
			return errors.New("paidSubGreeting is too long (max 4096)")
		}
	case ProxyURLKey:
		if err := settingsvalidation.ValidateProxyURLValue(value, storedSecretMarker); err != nil {
			return err
		}
	}
	return nil
}

func intPtr(value int) *int {
	return &value
}
