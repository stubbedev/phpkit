<?php
/**
 * Plugin Name: Demo
 */

function demo_posts(int $id): void
{
    $post = get_post($id);
    $row = get_post($id, ARRAY_A);
    $numbered = get_post($id, ARRAY_N);
    $ids = get_posts(['fields' => 'ids']);
    $all = get_posts(['post_type' => 'page']);
    $term = get_term(3, 'category');
    $now = current_time('timestamp');
    $mysql = current_time('mysql');
    $link = get_permalink($id);
    $single = get_post_meta($id, 'key', true);
    $inserted = wp_insert_post(['post_title' => 'x']);
    $checked = wp_insert_post(['post_title' => 'x'], true);
    $title = $post->post_title;
}

function demo_errors(): int
{
    $result = wp_insert_post(['post_title' => 'x'], true);
    if (is_wp_error($result)) {
        $message = $result->get_error_message();
        return 0;
    }
    $id = $result;
    return $id;
}

function demo_die(?WP_Post $post): string
{
    if ($post === null) {
        wp_die('missing');
    }
    $title = $post->post_title;
    return $title;
}

function demo_filters(WP_Post $post): void
{
    /**
     * Filters the demo title.
     *
     * @param string  $title The title.
     * @param WP_Post $post  The post.
     */
    $title = apply_filters('demo_title', $post->post_title, $post);
    $count = apply_filters('demo_count', 3);
    $flags = apply_filters('demo_flags', ['a' => true]);
    $content = apply_filters('the_content', 'text');
    $ref = apply_filters_ref_array('demo_ref', [10, $post]);
}

function demo_strings(string $path, string $sql): void
{
    $atts = shortcode_atts(['size' => 10, 'label' => 'x'], ['size' => 5]);
    $loose = shortcode_atts(['size' => 10], $_GET);
    $trailing = trailingslashit('/var/www');
    $untrailing = untrailingslashit('/var/www/');
    $any = trailingslashit($path);
    $host = wp_parse_url('https://example.com', PHP_URL_HOST);
    $port = wp_parse_url($path, PHP_URL_PORT);
    $parts = wp_parse_url($path);
    $escaped = esc_sql($sql);
    $escapedList = esc_sql(['a' => $sql, 'b' => 1]);
    $slashed = wp_slash("it's");
    $unslashed = stripslashes_from_strings_only('it\\\'s');
    $normalized = normalize_whitespace('  a  ');
}

function demo_db(wpdb $db): void
{
    $objects = $db->get_results('SELECT 1');
    $arrays = $db->get_results('SELECT 1', ARRAY_A);
    $prepared = $db->prepare("SELECT * FROM $db->posts WHERE ID = %d", 1);
    $query = new WP_Query(['post_type' => 'post']);
    $found = $query->get_posts();
    $option = get_option('demo');
    $minutes = HOUR_IN_SECONDS;
}

function demo_issues(int $id): string
{
    $post = get_post($id);
    return $post->post_title;
}

add_action('init', function (): void {
});
add_filter('the_title', fn(string $title): string => strtoupper($title), 10, 1);

function demo_globals(): string
{
    global $wpdb, $wp_query, $wp_rewrite, $unknown_global;
    $prefix = $wpdb->prefix;
    $queried = $wp_query->get_queried_object_id();
    $rules = $wp_rewrite;
    $other = $unknown_global;
    return $prefix;
}

function demo_init_callback(): void
{
}

function demo_hooks(): void
{
    add_action('save_post', function (int $id, WP_Post $post): void {
    }, 10, 2);
    add_action('save_post', function (int $id, WP_Post $post): void {
    });
    add_filter('the_title', fn(string $title, int $id): string => $title . $id, 10, 3);
    add_filter('the_title', fn(string $title, int $id = 0): string => $title . $id, 10, 2);
    add_action('init', 'demo_init_callback', 10, 2);
    add_action('init', 'demo_init_callback');
    add_action('init', function (...$args): void {
    }, 10, 5);
    add_action('init', function (): int {
        return 1;
    });
    add_filter('the_content', function (string $content): void {
    });
    add_action('init', 'demo_init_callback', 10, $GLOBALS['n']);
    add_action('init', [new Demo\Settings(), 'terms']);
}

function demo_documented_hooks(int $id): void
{
    /**
     * Fires after the demo is saved.
     *
     * @param int $id The post ID.
     */
    do_action('demo_saved', $id);
    /**
     * Fires with a count the call does not pass.
     *
     * @param int $id    The post ID.
     * @param int $count The count.
     */
    do_action('demo_counted', $id);
    /** @param int $id The post ID. */
    do_action('demo_inline', $id, 2);
    /**
     * Documents the statement before.
     *
     * @param int $id The post ID.
     */
    $unrelated = $id;
    do_action('demo_unrelated', $id, 2);
    /**
     * Filters the demo count.
     *
     * @param int $count The count.
     */
    $count = apply_filters('demo_filtered', $id, 3);
    /**
     * Fires without documented parameters.
     */
    do_action('demo_bare', $id, $count);
}
