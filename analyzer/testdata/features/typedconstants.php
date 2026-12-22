<?php

namespace Features\Constants;

use function PHPStan\dumpType;

class Typed
{
    const int A = 1;
    const string B = 5;
    const ?int C = null;
    const int|string D = 'x';
    final public const array E = [1];
    const self F = self::A;
    const float G = 1;
    const iterable K = [];

    public function f(): void
    {
        dumpType(self::A);
        dumpType(static::A);
        dumpType(static::D);
        dumpType(self::E);
        dumpType(self::G);
        dumpType(static::G);
    }
}

class TypedChild extends Typed
{
    const string A = 'a';
    const D = 'y';
    const int|string|float C = 1;
    final public const array E = [2];
}

interface HasConst
{
    const int X = 1;
}

class OverridesInterface implements HasConst
{
    const int X = 2;
}

class ParentConst
{
    public const P = 1;
    protected const Q = 1;
}

class ChildConst extends ParentConst
{
    private const P = 1;
    public const Q = 'x';
}
