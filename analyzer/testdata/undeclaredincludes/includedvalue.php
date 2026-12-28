<?php

namespace Undeclared\IncludedValue;

function configured()
{
    $config = require __DIR__ . '/includedconfig.php';

    return [$config['name'], $config['sizes']];
}

function once()
{
    return include_once __DIR__ . '/includedconfig.php';
}

function settings()
{
    $level = null;
    include __DIR__ . '/includedsettings.php';

    return [$level, $title, $sometimes ?? null];
}

function settingsOnce()
{
    $level = null;
    include_once __DIR__ . '/includedsettings.php';

    return $level;
}

function nothing()
{
    return include __DIR__ . '/includedsettings.php';
}

function given($given)
{
    return require __DIR__ . '/includedgiven.php';
}

function shared()
{
    include __DIR__ . '/includedshared.php';

    return [$one, $other];
}

function shown(): void
{
    $configured = configured();
    $once = once();
    $settings = settings();
    $settingsOnce = settingsOnce();
    $nothing = nothing();
    $given = given('a');
    $shared = shared();
}
