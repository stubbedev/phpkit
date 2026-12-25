<?php

declare(strict_types=1);

namespace FoundMethods;

class Magic
{
    /** @param list<int> $arguments */
    public function __call(string $name, array $arguments): int
    {
        return \count($arguments);
    }

    public function own(): int
    {
        return method_exists($this, 'envelope') ? $this->envelope() : 0;
    }

    public function through(): int
    {
        return $this->envelope();
    }
}

class Sub extends Magic
{
    public function envelope(): string
    {
        return 'text';
    }
}

/** @method float tagged() */
class Tagged extends Magic
{
}

class Calls
{
    public function found(Magic $magic): int
    {
        if (method_exists($magic, 'envelope')) {
            return $magic->envelope();
        }

        return $magic->envelope();
    }

    public function documented(Tagged $tagged): int
    {
        return method_exists($tagged, 'tagged') ? $tagged->tagged() : 0;
    }

    public function either(Magic|Sub $either): int
    {
        return method_exists($either, 'envelope') ? $either->envelope() : 0;
    }
}
