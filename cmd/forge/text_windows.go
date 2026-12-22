package main

import ui "github.com/caffinatedchicken/ReleaseForge/internal/winui"

var texts = map[string][2]string{ // en, da
	"candidate":         {"Release candidate:", "Release-kandidat:"},
	"pick":              {"Choose…", "Vælg…"},
	"check":             {"&Check", "&Tjek"},
	"keyFile":           {"Signing key:", "Signeringsnøgle:"},
	"testKey":           {"Make a &test key…", "Lav &testnøgle…"},
	"approve":           {"I have reviewed these files and &approve exactly them", "Jeg har gennemgået filerne og &godkender præcis dem"},
	"sign":              {"&Sign…", "&Signér…"},
	"verify":            {"&Verify…", "&Verificér…"},
	"intro":             {"BAWK Release Forge – step 1\r\n\r\n1. Choose the folder with an unsigned release candidate (the files + candidate.json from CI) and press Check.\r\n2. Read the review. Forge re-hashes every file and compares with what CI reported.\r\n3. Choose your signing key (the .pub must lie next to the .key).\r\n4. Tick that you approve exactly these files, then Sign. The passphrase is asked for in a separate, small signer window – this window never sees the key.\r\n\r\nNo network, nothing from the candidate is ever run. Signing approves an artifact; it does not prove the source code or the build were safe.\r\n\r\nTo try it out: \"Make a test key\" creates a TEST key. Releases signed with it are marked TEST and never count as real.", "BAWK Release Forge – trin 1\r\n\r\n1. Vælg mappen med en usigneret release-kandidat (filerne + candidate.json fra CI) og tryk Tjek.\r\n2. Læs gennemgangen. Forge hasher hver fil igen og sammenligner med det, CI rapporterede.\r\n3. Vælg din signeringsnøgle (.pub-filen skal ligge ved siden af .key-filen).\r\n4. Sæt flueben ved, at du godkender præcis disse filer, og tryk Signér. Adgangsfrasen spørges der om i et separat, lille signeringsvindue – dette vindue ser aldrig nøglen.\r\n\r\nIntet netværk, og intet fra kandidaten bliver nogensinde kørt. Signering godkender en fil; den beviser ikke, at kildekoden eller buildet var sikre.\r\n\r\nFor at prøve det: \"Lav testnøgle\" laver en TESTNØGLE. Releases signeret med den mærkes TEST og tæller aldrig som rigtige."},
	"pickCand":          {"Choose the release candidate folder", "Vælg mappen med release-kandidaten"},
	"pickKey":           {"Choose the signing key", "Vælg signeringsnøglen"},
	"pickTestDir":       {"Folder for the TEST key (not a repository, not a synced folder)", "Mappe til TESTNØGLEN (ikke et repo, ikke en synkroniseret mappe)"},
	"pickVerify":        {"Choose the folder of a signed release", "Vælg mappen med en signeret release"},
	"pickPub":           {"Choose the public key (.pub)", "Vælg den offentlige nøgle (.pub)"},
	"noCand":            {"Choose a candidate folder first.", "Vælg en kandidat-mappe først."},
	"reviewOK":          {"Review OK – read it, tick approve, choose the key, sign.", "Gennemgang OK – læs den, sæt flueben, vælg nøgle, signér."},
	"reviewBad":         {"Not signable – see the errors in the review.", "Kan ikke signeres – se fejlene i gennemgangen."},
	"candFolder":        {"Folder:", "Mappe:"},
	"reported":          {"Reported by CI (not independently verified):", "Rapporteret af CI (ikke uafhængigt verificeret):"},
	"measured":          {"Measured by Forge now:", "Målt af Forge nu:"},
	"checks":            {"Checks:", "Tjek:"},
	"canSign":           {"=> Can be signed after your approval.", "=> Kan signeres, når du har godkendt."},
	"cannotSign":        {"=> Cannot be signed.", "=> Kan ikke signeres."},
	"tagWarn":           {"[WARN]   ", "[ADVARSEL] "},
	"tagErr":            {"[ERROR]  ", "[FEJL]   "},
	"noPub":             {"No public key next to the key file: ", "Ingen offentlig nøgle ved siden af nøglefilen: "},
	"keyIs":             {"Key id %s", "Nøgle-id %s"},
	"isTest":            {"TEST key", "TESTNØGLE"},
	"syncWarn":          {"The key seems to be in a synchronised cloud folder.", "Nøglen ser ud til at ligge i en synkroniseret skymappe."},
	"gitWarn":           {"The key is inside a git repository.", "Nøglen ligger inde i et git-repo."},
	"signAnyway":        {"Real signing keys belong outside repositories and synced folders. Sign anyway?", "Rigtige signeringsnøgler hører hjemme uden for repos og synkroniserede mapper. Signér alligevel?"},
	"noSigner":          {"forge-sign.exe was not found next to forge.exe.", "forge-sign.exe blev ikke fundet ved siden af forge.exe."},
	"changed":           {"Something changed since the review. Read the new review before signing.", "Noget har ændret sig siden gennemgangen. Læs den nye gennemgang, før du signerer."},
	"exists":            {"%s already holds a manifest. Forge never overwrites – move the old signed folder away first.", "%s har allerede et manifest. Forge overskriver aldrig – flyt den gamle signed-mappe væk først."},
	"cancelled":         {"Signing cancelled – nothing was signed.", "Signering annulleret – intet blev signeret."},
	"signFailed":        {"Signing failed – nothing was signed.", "Signering mislykkedes – intet blev signeret."},
	"verifyFailedAfter": {"The new signature did not verify. Do not publish it.", "Den nye signatur kunne ikke verificeres. Udgiv den ikke."},
	"written":           {"Written to %s – upload manifest.json, manifest.json.minisig and RELEASE-SIGNATURE.txt with the release.", "Skrevet til %s – upload manifest.json, manifest.json.minisig og RELEASE-SIGNATURE.txt sammen med releasen."},
	"signed":            {"Signed %s %s (seq %d) and verified.", "Signeret %s %s (seq %d) og verificeret."},
	"signedTest":        {"Signed with a TEST key and verified – not a real release signature.", "Signeret med en TESTNØGLE og verificeret – ikke en rigtig release-signatur."},
	"verifyOK":          {"Signature and every file verified.", "Signatur og alle filer verificeret."},
	"verifyBad":         {"Verification FAILED.", "Verifikation MISLYKKEDES."},
	"stateBroken":       {"Could not read Forge's state (starting empty): ", "Kunne ikke læse Forges tilstand (starter tom): "},
	"stateSave":         {"Could not save Forge's state: ", "Kunne ikke gemme Forges tilstand: "},
}

func tr(k string) string {
	t := texts[k]
	if ui.Lang == "da" {
		return t[1]
	}
	return t[0]
}
