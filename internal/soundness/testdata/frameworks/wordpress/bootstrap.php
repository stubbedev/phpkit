<?php

$GLOBALS['@pdo']->setAttribute(PDO::ATTR_STRINGIFY_FETCHES, true);
require_once ABSPATH . 'wp-admin/includes/upgrade.php';
wp_install('App', 'ada', 'ada@example.com', true, '', 'secret');
register_taxonomy('genre', 'post');
wp_insert_term('Prose', 'genre');
wp_insert_post(['post_title' => 'One', 'post_content' => 'Text', 'post_status' => 'publish', 'post_author' => 1]);
update_post_meta(1, 'colour', 'red');
wp_set_current_user(1);
