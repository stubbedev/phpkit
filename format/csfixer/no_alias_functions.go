package csfixer

import (
	"maps"
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/token"
)

const (
	setAll      = "@all"
	setInternal = "@internal"
	setExif     = "@exif"
	setFTP      = "@ftp"
	setIMAP     = "@IMAP"
	setLDAP     = "@ldap"
	setMbreg    = "@mbreg"
	setMysqli   = "@mysqli"
	setOCI      = "@oci"
	setODBC     = "@odbc"
	setOpenssl  = "@openssl"
	setPcntl    = "@pcntl"
	setPg       = "@pg"
	setPosix    = "@posix"
	setSNMP     = "@snmp"
	setSodium   = "@sodium"
	setTime     = "@time"
)

// The aliases of each set, each followed by the function that it is one of.
const (
	aliasesInternal = `
diskfreespace disk_free_space
dns_check_record checkdnsrr
dns_get_mx getmxrr
session_commit session_write_close
stream_register_wrapper stream_wrapper_register
set_file_buffer stream_set_write_buffer
socket_set_blocking stream_set_blocking
socket_get_status stream_get_meta_data
socket_set_timeout stream_set_timeout
socket_getopt socket_get_option
socket_setopt socket_set_option
chop rtrim
close closedir
doubleval floatval
fputs fwrite
get_required_files get_included_files
ini_alter ini_set
is_double is_float
is_integer is_int
is_long is_int
is_real is_float
is_writeable is_writable
join implode
key_exists array_key_exists
magic_quotes_runtime set_magic_quotes_runtime
pos current
show_source highlight_file
sizeof count
strchr strstr
user_error trigger_error
`
	aliasesIMAP = `
imap_create imap_createmailbox
imap_fetchtext imap_body
imap_header imap_headerinfo
imap_listmailbox imap_list
imap_listsubscribed imap_lsub
imap_rename imap_renamemailbox
imap_scan imap_listscan
imap_scanmailbox imap_listscan
`
	aliasesLDAP = `
ldap_close ldap_unbind
ldap_modify ldap_mod_replace
`
	aliasesMysqli = `
mysqli_execute mysqli_stmt_execute
mysqli_set_opt mysqli_options
mysqli_escape_string mysqli_real_escape_string
`
	aliasesODBC = `
odbc_do odbc_exec
odbc_field_precision odbc_field_len
`
	aliasesMbreg = `
mbereg mb_ereg
mbereg_match mb_ereg_match
mbereg_replace mb_ereg_replace
mbereg_search mb_ereg_search
mbereg_search_getpos mb_ereg_search_getpos
mbereg_search_getregs mb_ereg_search_getregs
mbereg_search_init mb_ereg_search_init
mbereg_search_pos mb_ereg_search_pos
mbereg_search_regs mb_ereg_search_regs
mbereg_search_setpos mb_ereg_search_setpos
mberegi mb_eregi
mberegi_replace mb_eregi_replace
mbregex_encoding mb_regex_encoding
mbsplit mb_split
`
	aliasesOpenssl = `
openssl_get_publickey openssl_pkey_get_public
openssl_get_privatekey openssl_pkey_get_private
`
	aliasesPg     = `pg_exec pg_query`
	aliasesOCI    = `oci_free_cursor oci_free_statement`
	aliasesSodium = `sodium_crypto_scalarmult_base sodium_crypto_box_publickey_from_secretkey`
	aliasesExif   = `read_exif_data exif_read_data`
	aliasesFTP    = `ftp_quit ftp_close`
	aliasesPosix  = `posix_errno posix_get_last_error`
	aliasesPcntl  = `pcntl_errno pcntl_get_last_error`
	// aliasesTime are only aliases in a call without arguments.
	aliasesTime = `
mktime time
gmmktime time
`
)

var aliasSets = map[string]string{
	setInternal: aliasesInternal,
	setExif:     aliasesExif,
	setFTP:      aliasesFTP,
	setIMAP:     aliasesIMAP,
	setLDAP:     aliasesLDAP,
	setMbreg:    aliasesMbreg,
	setMysqli:   aliasesMysqli,
	setOCI:      aliasesOCI,
	setODBC:     aliasesODBC,
	setOpenssl:  aliasesOpenssl,
	setPcntl:    aliasesPcntl,
	setPg:       aliasesPg,
	setPosix:    aliasesPosix,
	setSNMP:     token.TextNone,
	setSodium:   aliasesSodium,
	setTime:     aliasesTime,
}

type aliased struct {
	function string
	bare     bool
}

type noAliasFunctions struct {
	onKind
	aliases map[string]aliased
}

func newNoAliasFunctions(o *options) fixer {
	every := slices.Sorted(maps.Keys(aliasSets))
	sets := o.texts(optionSets, []string{setInternal, setIMAP, setPg}, append([]string{setAll}, every...))
	if slices.Contains(sets, setAll) {
		sets = every
	}
	aliases := map[string]aliased{}
	for _, set := range sets {
		words := strings.Fields(aliasSets[set])
		for pair := range slices.Chunk(words, 2) {
			aliases[pair[0]] = aliased{function: pair[1], bare: set == setTime}
		}
	}
	return noAliasFunctions{onKind(token.Identifier), aliases}
}

func (r noAliasFunctions) fix(f *file) {
	for i := range f.Len() {
		name := f.At(i)
		if !name.Is(token.Identifier) {
			continue
		}
		to, ok := r.aliases[token.ToLowerASCII(name.Text)]
		if !ok {
			continue
		}
		open := f.Next(i)
		if !f.At(open).Is(token.LeftParen) || !f.IsGlobalCall(i) ||
			to.bare && len(f.Arguments(open, f.BlockEnd(open))) > 0 {
			continue
		}
		f.SetText(i, to.function)
	}
}
