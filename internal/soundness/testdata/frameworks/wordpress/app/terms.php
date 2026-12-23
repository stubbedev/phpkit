<?php

namespace App;

function terms(): void
{
    $term = get_term(1);
    $absent = get_term(999);
    $array = get_term(1, 'category', ARRAY_A);
    $terms = get_terms(['taxonomy' => 'category', 'hide_empty' => false]);
    $ids = get_terms(['taxonomy' => 'category', 'hide_empty' => false, 'fields' => 'ids']);
    $names = get_terms(['taxonomy' => 'category', 'hide_empty' => false, 'fields' => 'names']);
    $count = get_terms(['taxonomy' => 'category', 'hide_empty' => false, 'fields' => 'count']);
    $byName = get_term_by('slug', 'uncategorized', 'category');
    $missing = get_term_by('slug', 'nothing', 'category');
    $exists = term_exists('Uncategorized', 'category');
    $taxonomy = get_taxonomy('category');
    $taxonomies = get_taxonomies();
    $taxonomyObjects = get_taxonomies([], 'objects');
    $objectTaxonomies = get_object_taxonomies('post');
    $postTerms = wp_get_post_terms(1, 'category');
    $postCategories = wp_get_post_categories(1);
    $inserted = wp_insert_term('Verse', 'genre');
    $link = get_term_link(1);
    if ($term instanceof \WP_Term) {
        $id = $term->term_id;
        $name = $term->name;
        $parent = $term->parent;
        $used = $term->count;
    }
}
