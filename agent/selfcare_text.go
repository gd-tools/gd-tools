package agent

import (
	"fmt"
	"net/http"

	"github.com/gd-tools/gd-tools/ui"
)

type messageID string

const (
	titleHome              messageID = "title-home"
	titleLogin             messageID = "title-login"
	titleProfile           messageID = "title-profile"
	titleWhitelist         messageID = "title-whitelist"
	titleChange            messageID = "title-change"
	titleReset             messageID = "title-reset"
	loginFormInvalid       messageID = "login-form-invalid"
	loginEmailInvalid      messageID = "login-email-invalid"
	loginFailed            messageID = "login-failed"
	loggedOut              messageID = "logged-out"
	profileUnavailable     messageID = "profile-unavailable"
	changeInvalid          messageID = "change-invalid"
	changeNotSaved         messageID = "change-not-saved"
	nameUnchanged          messageID = "name-unchanged"
	nameUpdated            messageID = "name-updated"
	forwardMissing         messageID = "forward-missing"
	forwardExists          messageID = "forward-exists"
	forwardLimit           messageID = "forward-limit"
	forwardAdded           messageID = "forward-added"
	forwardNotFound        messageID = "forward-not-found"
	forwardDeleted         messageID = "forward-deleted"
	unknownAction          messageID = "unknown-action"
	whitelistMapsFailed    messageID = "whitelist-maps-failed"
	whitelistRestricted    messageID = "whitelist-restricted"
	whitelistForbidden     messageID = "whitelist-forbidden"
	whitelistDuplicate     messageID = "whitelist-duplicate"
	whitelistInvalid       messageID = "whitelist-invalid"
	entryNotSaved          messageID = "entry-not-saved"
	entrySaved             messageID = "entry-saved"
	entryNotFound          messageID = "entry-not-found"
	entryNotDeleted        messageID = "entry-not-deleted"
	entryDeleted           messageID = "entry-deleted"
	currentPasswordInvalid messageID = "current-password-invalid"
	passwordHashFailed     messageID = "password-hash-failed"
	passwordChanged        messageID = "password-changed"
	passwordMissing        messageID = "password-missing"
	passwordMismatch       messageID = "password-mismatch"
	passwordTooShort       messageID = "password-too-short"
	resetFormInvalid       messageID = "reset-form-invalid"
	resetPrepared          messageID = "reset-prepared"
	resetLinkIncomplete    messageID = "reset-link-incomplete"
	resetLinkInvalid       messageID = "reset-link-invalid"
	resetPasswordNotSaved  messageID = "reset-password-not-saved"
	resetPasswordChanged   messageID = "reset-password-changed"
	internalError          messageID = "internal-error"
	methodNotAllowed       messageID = "method-not-allowed"
)

// selfcareText contains the labels and messages shared by handlers and redirects.
var selfcareText = map[messageID]struct{ german, english string }{
	titleHome:              {"Start", "Home"},
	titleLogin:             {"Anmeldung", "Sign in"},
	titleProfile:           {"Konto-Einstellungen", "Account settings"},
	titleWhitelist:         {"Reputation", "Reputation"},
	titleChange:            {"Passwort ändern", "Change password"},
	titleReset:             {"Passwort zurücksetzen", "Reset password"},
	loginFormInvalid:       {"Die Anmeldung konnte nicht verarbeitet werden.", "The sign-in request could not be processed."},
	loginEmailInvalid:      {"Die Email-Adresse ist ungültig.", "The email address is invalid."},
	loginFailed:            {"Die Anmeldung ist fehlgeschlagen.", "Sign-in failed."},
	loggedOut:              {"Sie wurden abgemeldet.", "You have been signed out."},
	profileUnavailable:     {"Das Profil konnte nicht geladen werden.", "The profile could not be loaded."},
	changeInvalid:          {"Die Änderung konnte nicht verarbeitet werden.", "The change could not be processed."},
	changeNotSaved:         {"Die Änderung konnte nicht gespeichert werden.", "The change could not be saved."},
	nameUnchanged:          {"Der Name ist unverändert.", "The name is unchanged."},
	nameUpdated:            {"Der Name wurde aktualisiert.", "The name was updated."},
	forwardMissing:         {"Bitte geben Sie eine Weiterleitungsadresse ein.", "Enter a forwarding address."},
	forwardExists:          {"Die Weiterleitung ist schon vorhanden.", "This forwarding address already exists."},
	forwardLimit:           {"Es sind maximal %d Weiterleitungen erlaubt.", "You can set up to %d forwarding addresses."},
	forwardAdded:           {"Die Weiterleitung wurde hinzugefügt.", "The forwarding address was added."},
	forwardNotFound:        {"Die Weiterleitung wurde nicht gefunden.", "The forwarding address was not found."},
	forwardDeleted:         {"Die Weiterleitung wurde gelöscht.", "The forwarding address was removed."},
	unknownAction:          {"Unbekannte Aktion.", "Unknown action."},
	whitelistMapsFailed:    {"Änderung gespeichert. Die Rspamd-Maps konnten nicht vollständig aktualisiert werden.", "Change saved. Rspamd maps could not be fully updated."},
	whitelistRestricted:    {"Diese Domain kann nicht freigegeben werden. Verwenden Sie eine vollständige Absenderadresse.", "This domain cannot be allowed. Use a complete sender address instead."},
	whitelistForbidden:     {"Zugriff verweigert.", "Access denied."},
	whitelistDuplicate:     {"Der Eintrag ist bereits vorhanden.", "This entry already exists."},
	whitelistInvalid:       {"Bitte geben Sie eine gültige Absenderadresse oder Domain ein.", "Enter a valid sender address or domain."},
	entryNotSaved:          {"Der Eintrag konnte nicht gespeichert werden.", "The entry could not be saved."},
	entrySaved:             {"Der Eintrag wurde gespeichert.", "The entry was saved."},
	entryNotFound:          {"Der Eintrag wurde nicht gefunden.", "The entry was not found."},
	entryNotDeleted:        {"Der Eintrag konnte nicht gelöscht werden.", "The entry could not be removed."},
	entryDeleted:           {"Der Eintrag wurde gelöscht.", "The entry was removed."},
	currentPasswordInvalid: {"Das aktuelle Passwort stimmt nicht.", "The current password is incorrect."},
	passwordHashFailed:     {"Das Passwort konnte nicht verschlüsselt werden.", "The password could not be secured."},
	passwordChanged:        {"Das Passwort wurde geändert.", "The password was changed."},
	passwordMissing:        {"Bitte geben Sie ein neues Passwort ein.", "Enter a new password."},
	passwordMismatch:       {"Die beiden Passwörter stimmen nicht überein.", "The passwords do not match."},
	passwordTooShort:       {"Das Passwort muss mindestens 8 Zeichen lang sein.", "The password must be at least 8 characters long."},
	resetFormInvalid:       {"Die Anfrage konnte nicht verarbeitet werden.", "The request could not be processed."},
	resetPrepared:          {"Falls für dieses Konto eine Wiederherstellungsadresse hinterlegt ist, wurde ein Passwort-Reset vorbereitet.", "If this account has a recovery address, a password reset has been prepared."},
	resetLinkIncomplete:    {"Der Link ist ungültig oder unvollständig.", "The link is invalid or incomplete."},
	resetLinkInvalid:       {"Der Link ist ungültig, abgelaufen oder wurde bereits verwendet.", "The link is invalid, has expired, or has already been used."},
	resetPasswordNotSaved:  {"Das neue Passwort konnte nicht gespeichert werden. Möglicherweise ist der Link abgelaufen.", "The new password could not be saved. The link may have expired."},
	resetPasswordChanged:   {"Das Passwort wurde geändert. Sie können sich jetzt anmelden.", "The password was changed. You can now sign in."},
	internalError:          {"Interner Fehler", "Internal server error"},
	methodNotAllowed:       {"Methode nicht erlaubt", "Method not allowed"},
}

func (id messageID) Localize(lang ui.Language) string {
	text := selfcareText[id]
	if id == forwardLimit {
		return fmt.Sprintf(lang.Text(text.german, text.english), MaxForwards)
	}
	return lang.Text(text.german, text.english)
}

func (sm *SessionManager) serveError(w http.ResponseWriter, r *http.Request, message messageID, status int) {
	lang := ui.RequestLanguage(r, sm.Language)
	lang.SetHeaders(w)
	http.Error(w, message.Localize(lang), status)
}
