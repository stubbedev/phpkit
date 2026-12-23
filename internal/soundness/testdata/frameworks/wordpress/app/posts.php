<?php

namespace App;

function posts(): void
{
    $post = get_post(1);
    $absent = get_post(999);
    $array = get_post(1, ARRAY_A);
    $numbered = get_post(1, ARRAY_N);
    $posts = get_posts(['numberposts' => 5]);
    $ids = get_posts(['numberposts' => 5, 'fields' => 'ids']);
    $title = get_the_title(1);
    $link = get_permalink(1);
    $meta = get_post_meta(1, 'colour', true);
    $metas = get_post_meta(1, 'colour');
    $type = get_post_type(1);
    $status = get_post_status(1);
    $object = get_post_type_object('post');
    $types = get_post_types();
    $typeObjects = get_post_types([], 'objects');
    $inserted = wp_insert_post(['post_title' => 'Two']);
    $insertedOrError = wp_insert_post(['post_title' => 'Three'], true);
    $updated = wp_update_post(['ID' => 1, 'post_title' => 'New']);
    $trashed = wp_trash_post(999);
    $count = wp_count_posts();
    $published = $count->publish;
}

function fields(): void
{
    $post = get_post(1);
    if ($post === null) {
        return;
    }
    $id = $post->ID;
    $author = $post->post_author;
    $title = $post->post_title;
    $date = $post->post_date;
    $parent = $post->post_parent;
    $order = $post->menu_order;
    $comments = $post->comment_count;
    $all = $post->to_array();
}

function querying(): void
{
    $query = new \WP_Query(['post_type' => 'post']);
    $posts = $query->posts;
    $found = $query->found_posts;
    $pages = $query->max_num_pages;
    $count = $query->post_count;
    $have = $query->have_posts();
    $var = $query->get('post_type');
    $single = $query->is_single();
}
