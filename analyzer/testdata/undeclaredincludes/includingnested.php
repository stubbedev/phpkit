<?php

namespace Undeclared\IncludingNested;

function nested()
{
    include __DIR__ . '/includednested.php';

    return [$outer, $level, $title, $both];
}

function onlyOnce()
{
    include_once __DIR__ . '/includedsettings.php';

    return [$level, $title];
}

function onceOver()
{
    $level = 'none';
    include_once __DIR__ . '/includedsettings.php';

    return $level;
}

function nestedOnce()
{
    require_once __DIR__ . '/includednested.php';

    return [$level, $both];
}

$nested = nested();
$onlyOnce = onlyOnce();
$onceOver = onceOver();
$nestedOnce = nestedOnce();
