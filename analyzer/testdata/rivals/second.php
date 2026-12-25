<?php

namespace Rivals;

if (!function_exists('Rivals\shimmed')) {
    function shimmed(int $of): int
    {
        return $of + 1;
    }
}

function helper(string $text, string $more): string
{
    return $text . $more . STEP;
}

const STEP = 'second';
define('Rivals\DEFINED', 'second');

if (getenv('ORACLE') !== false) {
    class_alias(Mysql::class, 'Rivals\Database');
}

echo helper('a', 'b'), strlen(STEP);
