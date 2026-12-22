<?php

namespace Features\Overrides;

interface Shape
{
    public const SIDES = 1;
    public function area(): float;
}

class Base
{
    public const NAME = 'a';
    public int $p = 1;

    public function f(): void
    {
    }

    private function hidden(): void
    {
    }

    public static function s(): void
    {
    }
}

class Child extends Base implements Shape
{
    #[\Override]
    public const NAME = 'b';
    #[\Override]
    public const OTHER = 'b';
    #[\Override]
    public const SIDES = 2;
    #[\Override]
    public int $p = 2;
    #[\Override]
    public int $q = 2;

    #[\Override]
    public function f(): void
    {
    }

    #[\Override]
    public function g(): void
    {
    }

    #[\Override]
    private function hidden(): void
    {
    }

    #[\Override]
    public static function s(): void
    {
    }

    #[\Override]
    public function area(): float
    {
        return 1.0;
    }

    #[\Override]
    public function __construct()
    {
        $this->hidden();
    }
}

#[\Override]
class OnClass
{
}

#[\Override]
function onFunction(): void
{
}

trait T
{
    #[\Override]
    public function t(): void
    {
    }
}

class UsesT
{
    use T;
}
