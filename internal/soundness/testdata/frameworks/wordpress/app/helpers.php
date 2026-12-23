<?php

namespace App;

function options(): void
{
    $name = get_option('blogname');
    $missing = get_option('nothing', 5);
    $added = add_option('fresh', 'x');
    $updated = update_option('fresh', 'y');
    $deleted = delete_option('fresh');
    $transient = get_transient('none');
    $stored = set_transient('t', [1], 60);
    $cached = wp_cache_get('none');
    $site = get_bloginfo('name');
    $home = home_url('/x');
    $admin = admin_url();
    $uploads = wp_upload_dir();
    $locale = get_locale();
}

function texts(string $text): void
{
    $html = esc_html($text);
    $attribute = esc_attr($text);
    $url = esc_url('http://example.com/?a=1&b=2');
    $clean = sanitize_text_field($text);
    $key = sanitize_key($text);
    $title = sanitize_title($text);
    $kses = wp_kses_post('<b>x</b><script>');
    $trimmed = wp_trim_words('one two three', 2);
    $paragraphs = wpautop("a\n\nb");
    $slashed = wp_slash("it's");
    $slashedAll = wp_slash(['a' => "it's"]);
    $unslashed = wp_unslash("it\\'s");
    $trailing = trailingslashit('/a');
    $untrailing = untrailingslashit('/a/');
    $trailingText = trailingslashit($text);
    $normalized = normalize_whitespace(" a  b ");
    $escaped = esc_sql("it's");
    $encoded = wp_json_encode(['a' => 1]);
    $translated = _x('Posts', 'menu');
    $plural = _n('post', 'posts', 2);
    $absolute = absint('-5');
    $boolean = wp_validate_boolean('false');
    $size = size_format(2048);
    $number = number_format_i18n(1234.5, 1);
    $stripped = wp_strip_all_tags('<b>x</b>');
}

function parsing(): void
{
    $args = wp_parse_args(['a' => 1], ['b' => 2]);
    $query = wp_parse_args('a=1&b=2');
    $url = wp_parse_url('http://example.com:80/a?b=c');
    $host = wp_parse_url('http://example.com/a', PHP_URL_HOST);
    $port = wp_parse_url('http://example.com:80/a', PHP_URL_PORT);
    $bad = wp_parse_url('http:///x');
    $list = wp_parse_id_list('1,2,3');
    $words = wp_parse_list('a, b');
    $plucked = wp_list_pluck([['id' => 1], ['id' => 2]], 'id');
    $filtered = wp_list_filter([['id' => 1], ['id' => 2]], ['id' => 1]);
    $keyed = wp_list_pluck([['id' => 1, 'name' => 'a'], ['id' => 2, 'name' => 'b']], 'name', 'id');
    $names = wp_list_pluck(get_users(), 'user_login', 'ID');
    $titles = wp_list_pluck(get_posts(), 'post_title');
    $added = add_query_arg('a', '1', 'http://example.com');
    $removed = remove_query_arg('a', 'http://example.com?a=1');
    $attributes = shortcode_atts(['a' => 1, 'b' => 'x'], ['a' => '2'], 'code');
    $mysql = current_time('mysql');
    $timestamp = current_time('timestamp');
    $datetime = current_datetime();
    $date = wp_date('Y-m-d');
    $zone = wp_timezone();
    $formatted = mysql2date('Y', '2024-01-02 03:04:05');
    $uuid = wp_generate_uuid4();
    $password = wp_generate_password();
    $nonce = wp_create_nonce('a');
    $verified = wp_verify_nonce('x', 'a');
    $response = wp_remote_get('http://example.com/');
    $failed = is_wp_error($response);
    $code = wp_remote_retrieve_response_code($response);
    $body = wp_remote_retrieve_body($response);
}

function shout(string $text): string
{
    return strtoupper($text);
}

function hooks(): void
{
    $filter = add_filter('app_name', 'App\shout');
    $filtered = apply_filters('app_name', 'x');
    $number = apply_filters('app_number', 5);
    $has = has_filter('app_name', 'App\shout');
    $none = has_filter('nothing');
    $did = did_action('init');
    $doing = doing_action('init');
    $removed = remove_filter('app_name', 'App\shout');
    $error = new \WP_Error('code', 'Message', ['status' => 1]);
    $code = $error->get_error_code();
    $message = $error->get_error_message();
    $messages = $error->get_error_messages();
    $has = $error->has_errors();
}
