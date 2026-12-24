<?php

namespace Privconst;

interface HasLimit
{
    public const LIMIT = 1;
}

class Base
{
    private const LIMIT = 'x';

    public function own(): string
    {
        return self::LIMIT;
    }
}

class Child extends Base implements HasLimit
{
    public function limit(): int
    {
        return self::LIMIT;
    }

    public function viaStatic(): int
    {
        return static::LIMIT;
    }
}

function outside(): int
{
    return Child::LIMIT;
}

echo outside(), (new Child)->limit(), (new Child)->viaStatic(), (new Child)->own();
