<?php

namespace Tests\api;

class Shared
{
    public static function rows(): iterable
    {
        yield 'first' => ['a'];
    }
}
