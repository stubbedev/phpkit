<?php
if (str_starts_with(PHP_VERSION, '8.1.')) {
    require_once __DIR__ . '/old/text.php';
}
if (PHP_VERSION_ID >= 80400) {
    require_once __DIR__ . '/new/text.php';
}
function later() { require __DIR__ . '/never/inside.php'; }
if (function_exists('somewhere')) {
    require __DIR__ . '/maybe.php';
}
require __DIR__ . '/gone.php';
if (PHP_VERSION_ID >= 80500) {
    return require __DIR__ . '/newest.php';
}
require __DIR__ . '/older.php';
return;
require __DIR__ . '/never/after.php';
