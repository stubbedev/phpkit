<?php
/*
 * Plugin Name: Shop
 */

add_action('init', 'shop_start');
add_action('save_post_product', 'shop_saved');
add_filter('shop_price', [new Shop_Prices(), 'round']);
add_action('shop_nightly', function () { shop_clean(); });
add_shortcode('shop', 'shop_shortcode');
register_activation_hook(__FILE__, 'shop_install');
add_action('rest_api_init', function () {
    register_rest_route('shop/v1', '/orders', ['methods' => 'GET', 'callback' => 'shop_orders', 'permission_callback' => [Shop_Prices::class, 'allowed']]);
});

function shop_start() { wp_schedule_event(time(), 'daily', 'shop_nightly'); }
function shop_saved($id) {}
function shop_clean() {}
function shop_shortcode($attributes) { return apply_filters('shop_price', 1.5); }
function shop_install() {}
function shop_orders() { do_action('save_post_' . $_GET['type']); }
function shop_unused() {}

class Shop_Prices
{
    public function round($price) { return round($price); }
    public static function allowed() { return true; }
}

class Shop_Widget extends WP_Widget
{
    public function widget($args, $instance) {}
}
