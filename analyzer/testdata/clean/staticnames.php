<?php

namespace StaticNames\Kept;

class Tally
{
    public static int $count = 0;

    public static function raise(): void
    {
        self::$count = 1;
    }
}

class Inherits extends Tally
{
}

class Redeclares extends Tally
{
    public static int $count = 0;
}

final class Dies
{
    public function __destruct()
    {
        Tally::$count = 1;
    }
}

namespace StaticNames;

use StaticNames\Kept\Dies;
use StaticNames\Kept\Inherits;
use StaticNames\Kept\Redeclares;
use StaticNames\Kept\Tally;
use StaticNames\Kept\Tally as Renamed;

function renamed(): bool
{
    $gone = new Dies();
    Renamed::$count = 0;
    unset($gone);

    return Renamed::$count === 0;
}

function inherited(): bool
{
    $gone = new Dies();
    Inherits::$count = 0;
    unset($gone);

    return Inherits::$count === 0;
}

function redeclared(): bool
{
    $gone = new Dies();
    Redeclares::$count = 0;
    unset($gone);

    return Redeclares::$count === 0;
}

function inheritedByCall(): bool
{
    Inherits::$count = 0;
    Tally::raise();

    return Inherits::$count === 0;
}

function redeclaredByCall(): bool
{
    Redeclares::$count = 0;
    Tally::raise();

    return Redeclares::$count === 0;
}

function writtenByName(): bool
{
    Renamed::$count = 0;
    Tally::$count = 1;

    return Renamed::$count === 0;
}

function writtenByParent(): bool
{
    Inherits::$count = 0;
    Tally::$count = 1;

    return Inherits::$count === 0;
}

function writtenByChild(): bool
{
    Tally::$count = 0;
    Inherits::$count = 1;

    return Tally::$count === 0;
}

function redeclaredByName(): bool
{
    Redeclares::$count = 0;
    Tally::$count = 1;

    return Redeclares::$count === 0;
}
