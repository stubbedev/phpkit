package wordpress

import (
	"path/filepath"
	"strings"

	"github.com/stubbedev/phpkit/ast"
	"github.com/stubbedev/phpkit/plugins/calling"
	"github.com/stubbedev/phpkit/token"
)

const (
	namespaceWP     = `WP_`
	namespaceWC     = `WC_`
	classWalker     = `Walker`
	classWidget     = `WP_Widget`
	classCLI        = `WP_CLI`
	addCommand      = "add_command"
	hookTakers      = "add_action add_filter"
	hookCalls       = "do_action do_action_ref_array do_action_deprecated apply_filters apply_filters_ref_array apply_filters_deprecated"
	fileHooks       = "register_activation_hook register_deactivation_hook register_uninstall_hook"
	shortcodes      = "add_shortcode"
	pagesLate       = "add_menu_page add_theme_page add_options_page add_management_page add_dashboard_page add_users_page add_plugins_page add_posts_page add_media_page add_links_page add_pages_page add_comments_page"
	subPages        = "add_submenu_page"
	boxes           = "add_meta_box wp_add_dashboard_widget add_settings_section add_settings_field register_setting"
	restRoutes      = "register_rest_route"
	blocks          = "register_block_type register_block_type_from_metadata register_post_type register_taxonomy register_meta register_block_pattern wp_register_ability"
	widgets         = "register_widget"
	widgetMethods   = "widget form update"
	schedulesLate   = "wp_schedule_event"
	schedulesOnce   = "wp_schedule_single_event"
	userCalls       = "add_rewrite_endpoint add_user_page wp_register_sidebar_widget wp_register_widget_control"
	templateCalls   = "get_template_part locate_template load_template get_header get_footer get_sidebar comments_template"
	templatePrefix  = "get_"
	templatePart    = "get_template_part"
	commentsStart   = "comments_"
	commentsFile    = "comments"
	pluginHeader    = "Plugin Name:"
	themesPart      = "/themes/"
	mustUsePart     = "/mu-plugins/"
	pathSlash       = "/"
	pageCallbackAt  = 4
	subCallbackAt   = 5
	boxCallbackAt   = 2
	widgetControlAt = 2
	eventHookAt     = 2
)

// calls tells what WordPress runs of a plugin or a theme: the callbacks of hooks, pages, blocks,
// routes and events, and the files that it loads.
func calls() calling.Rules {
	const none = calling.None
	taking := func(kind calling.Kind, names string, handler, on int) calling.Registering {
		return calling.Registering{Kind: kind, Functions: strings.Fields(names), Handler: handler, On: on, Methods: calling.Methods{First: []string{token.TextInvoke}}}
	}
	triggers := func(names string, on int) calling.Triggering {
		return calling.Triggering{Kind: calling.Event, Functions: strings.Fields(names), On: on, Of: none}
	}
	command := calling.Registering{Kind: calling.Command, Classes: []string{classCLI}, Functions: []string{addCommand}, Handler: 1, Methods: calling.Methods{Each: []string{calling.Any}}}
	widget := taking(calling.Template, widgets, 0, none)
	widget.Methods = calling.Methods{Each: strings.Fields(widgetMethods)}
	return calling.Rules{
		Own: []string{namespaceWP, namespaceWC, classWalker},
		Registering: []calling.Registering{
			taking(calling.Event, hookTakers, callbackArg, 0),
			taking(calling.Setup, fileHooks, 1, none),
			taking(calling.Template, shortcodes, 1, 0),
			taking(calling.Route, pagesLate, pageCallbackAt, none),
			taking(calling.Route, subPages, subCallbackAt, none),
			taking(calling.Template, boxes, boxCallbackAt, none),
			taking(calling.Template, userCalls, widgetControlAt, none),
			taking(calling.Route, restRoutes, 2, none),
			taking(calling.Template, blocks, 1, none),
			taking(calling.Template, blocks, 2, none),
			widget, command,
		},
		Triggering: []calling.Triggering{triggers(hookCalls, 0), triggers(schedulesLate, eventHookAt), triggers(schedulesOnce, 1)},
		Conventions: []calling.Convention{
			{Kind: calling.Template, Base: classWidget, Methods: calling.Methods{Each: strings.Fields(widgetMethods)}},
		},
		Code: []calling.Code{
			{In: isLoaded, Read: loadedFile},
			{In: func(_, src string) bool {
				return strings.Contains(src, templatePrefix) || strings.Contains(src, commentsStart)
			}, Read: templates},
		},
	}
}

// isLoaded tells whether WordPress loads a file by itself, as it does the main one of a plugin.
func isLoaded(path, src string) bool {
	path = filepath.ToSlash(path)
	return strings.Contains(src, pluginHeader) || strings.Contains(path, themesPart) || strings.Contains(path, mustUsePart)
}

func loadedFile(in calling.Reading, found *calling.Found) {
	call := calling.Call{Kind: calling.File, Runs: calling.Target{Path: in.Name}, Itself: true}
	if !strings.Contains(in.Src, pluginHeader) {
		call.Certainty = calling.Possible
		found.Run(calling.Call{Kind: calling.File, Runs: call.Runs, On: calling.Subject{Name: strings.TrimSuffix(filepath.ToSlash(in.Name), token.TextSourceExtension)}, Itself: true})
	}
	found.Run(call)
}

// templates finds the files of a theme that a call has loaded, as get_template_part('content') and
// get_header().
func templates(in calling.Reading, found *calling.Found) {
	names := strings.Fields(templateCalls)
	ast.Walk(in.Tree.Program(), func(n ast.Node) bool {
		c, ok := in.Written(n)
		if !ok || c.Kind() != ast.KindCall {
			return true
		}
		for _, name := range names {
			if !token.EqualFoldASCII(name, c.Name) {
				continue
			}
			x, given := in.Argument(c, 0)
			switch start, isPart := strings.CutPrefix(name, templatePrefix); {
			case strings.HasPrefix(name, commentsStart):
				template(found, c.At, commentsFile)
			case isPart && name != templatePart:
				template(found, c.At, start+calling.Any)
			case given:
				for _, on := range in.Subjects(x) {
					template(found, c.At, strings.TrimSuffix(strings.TrimPrefix(on.Name, pathSlash), token.TextSourceExtension)+calling.Any)
				}
			}
		}
		return true
	})
}

func template(found *calling.Found, at ast.Span, name string) {
	found.Trigger(calling.Trigger{Kind: calling.File, On: calling.Subject{Name: calling.Any + pathSlash + name}, At: at, Certainty: calling.Possible})
}
