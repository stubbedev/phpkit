<?php

namespace Features\Constants;

use function PHPStan\dumpType;

class Typed
{
    const int A = 1;
    const int|string D = 'x';
}

class TypedChild extends Typed
{
    const string A = 'a';
    const D = 'y';
    const int|string|float C = 1;
    final public const array E = [2];
}

function dynamic(Typed $t, string $name, int $i): void
{
    dumpType(Typed::{'A'});
    dumpType(Typed::{$name});
    dumpType($t::{$name});
    dumpType($t::A);
    $n = 'D';
    dumpType(Typed::{$n});
    dumpType(Unit::{'One'});
    dumpType(Unit::{$name});
    dumpType(Typed::{'class'});
}

enum Unit
{
    case One;
}
