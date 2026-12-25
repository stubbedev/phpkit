<?php

namespace Rivals;

interface Dialect {}

final class Sqlite implements Dialect {}

final class Mysql implements Dialect {}

if (!function_exists('Rivals\shimmed')) {
    function shimmed(int $of): int
    {
        return $of;
    }
}

function helper(int $by): int
{
    return $by + STEP;
}

const STEP = 1;
define('Rivals\DEFINED', 'first');

if (getenv('SQLITE') === false) {
    class_alias(Mysql::class, 'Rivals\Database');
    define('Rivals\CHOSEN', 5);
} else {
    class_alias(Sqlite::class, 'Rivals\Database');
    define('Rivals\CHOSEN', 'five');
}

echo helper(2), intdiv(10, STEP), shimmed(3), CHOSEN;
