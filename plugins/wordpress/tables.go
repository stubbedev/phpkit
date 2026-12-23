package wordpress

import (
	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/types"
)

const (
	classDatabase = "wpdb"

	propPrefix            = "prefix"
	propBasePrefix        = "base_prefix"
	propPosts             = "posts"
	propPostMeta          = "postmeta"
	propComments          = "comments"
	propCommentMeta       = "commentmeta"
	propLinks             = "links"
	propOptions           = "options"
	propTerms             = "terms"
	propTermMeta          = "termmeta"
	propTermRelationships = "term_relationships"
	propTermTaxonomy      = "term_taxonomy"
	propUsers             = "users"
	propUserMeta          = "usermeta"
	propBlogs             = "blogs"
	propBlogMeta          = "blogmeta"
	propRegistrationLog   = "registration_log"
	propSignups           = "signups"
	propSite              = "site"
	propSiteMeta          = "sitemeta"
)

var tables = map[string]types.StringFlags{
	propPrefix: types.Literal, propBasePrefix: types.Literal,
	propPosts: tableName, propPostMeta: tableName, propComments: tableName, propCommentMeta: tableName, propLinks: tableName,
	propOptions: tableName, propTerms: tableName, propTermMeta: tableName, propTermRelationships: tableName, propTermTaxonomy: tableName,
	propUsers: tableName, propUserMeta: tableName, propBlogs: tableName, propBlogMeta: tableName, propRegistrationLog: tableName,
	propSignups: tableName, propSite: tableName, propSiteMeta: tableName,
}

const tableName = types.Literal | types.NonEmpty | types.NonFalsy

// tableNames are written by developers, in the configuration and in WordPress,
// so queries may be built of them.
type tableNames struct{}

func (tableNames) PropertyType(dst *types.Arena, x analyzer.MemberAccess, declared types.Type) (types.Type, bool) {
	flags, ok := tables[x.Name]
	if !ok || !x.Class.Extends(classDatabase) {
		return types.Type{}, false
	}
	return dst.Map(declared, func(atom types.Type) (types.Type, bool) {
		if atom.Kind() != types.KindString {
			return types.Type{}, false
		}
		return dst.String(flags), true
	}), true
}
