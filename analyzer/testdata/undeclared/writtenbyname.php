<?php

namespace Undeclared\WrittenByName;

function takesInt(int $n): void
{
}

function parsed($x, string $query)
{
    $r = &$x;
    takesInt($x);
    parse_str($query);
    return is_array($x);
}

function parsedStatic(string $query)
{
    static $n = 0;
    $got = $n;
    parse_str($query);
    return $got;
}

function parsedMultibyte(string $query)
{
    static $n = 0;
    $got = $n;
    mb_parse_str($query);
    return $got . $made;
}

function parsedIntoArray(string $query)
{
    static $n = 0;
    $got = $n;
    parse_str($query, $all);
    return $got;
}

function extractedStatic(array $all)
{
    static $n = 0;
    $got = $n;
    extract($all);
    return $got;
}

extractedStatic(['n' => 'x']);
extractedStatic(['n' => 'x']);
