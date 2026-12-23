<?php

namespace App;

function users(): void
{
    $user = get_user_by('id', 1);
    $absent = get_user_by('login', 'nobody');
    $data = get_userdata(1);
    $current = wp_get_current_user();
    $id = get_current_user_id();
    $users = get_users();
    $ids = get_users(['fields' => 'ID']);
    $can = current_user_can('edit_posts');
    $meta = get_user_meta(1, 'nickname', true);
    $metas = get_user_meta(1, 'nickname');
    $allMeta = get_user_meta(1);
    $exists = username_exists('ada');
    $missing = email_exists('no@example.com');
    $role = get_role('editor');
    $created = wp_create_user('bob', 'secret', 'bob@example.com');
    $userId = $current->ID;
    $login = $current->user_login;
    $roles = $current->roles;
    $caps = $current->allcaps;
}

function database(): void
{
    global $wpdb;
    $prefix = $wpdb->prefix;
    $table = $wpdb->posts;
    $var = $wpdb->get_var('SELECT 1');
    $row = $wpdb->get_row("SELECT * FROM $wpdb->posts LIMIT 1");
    $assoc = $wpdb->get_row("SELECT * FROM $wpdb->posts LIMIT 1", ARRAY_A);
    $numbered = $wpdb->get_row("SELECT * FROM $wpdb->posts LIMIT 1", ARRAY_N);
    $rows = $wpdb->get_results("SELECT * FROM $wpdb->posts");
    $assocs = $wpdb->get_results("SELECT * FROM $wpdb->posts", ARRAY_A);
    $keyed = $wpdb->get_results("SELECT * FROM $wpdb->posts", OBJECT_K);
    $column = $wpdb->get_col("SELECT ID FROM $wpdb->posts");
    $prepared = $wpdb->prepare("SELECT * FROM $wpdb->posts WHERE ID = %d", 1);
    $inserted = $wpdb->insert($wpdb->options, ['option_name' => uniqid('o'), 'option_value' => 'v', 'autoload' => 'no']);
    $updated = $wpdb->update($wpdb->options, ['option_value' => 'w'], ['option_name' => 'none']);
    $deleted = $wpdb->delete($wpdb->options, ['option_name' => 'none']);
    $error = $wpdb->last_error;
}
