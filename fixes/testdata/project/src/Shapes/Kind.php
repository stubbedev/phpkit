<?php

declare(strict_types=1);

namespace App\Shapes;

abstract class Kind
{
    abstract protected function kind(): self;

    public function name(): string
    {
        return static::class;
    }
}
