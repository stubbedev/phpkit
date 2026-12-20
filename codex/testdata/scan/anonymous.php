<?php

namespace App;

interface Shape
{
}

class Base
{
    /** @var array<string, int> */
    protected array $counts = [];

    public function name(): static
    {
        return $this;
    }
}

function make(): object
{
    return new class (1, 'a') extends Base implements Shape {
        /** @var list<int> */
        public array $items = [];

        public function __construct(private int $id, public readonly string $label)
        {
        }

        public function copy(): self
        {
            return new class {
                public function id(): int
                {
                    return 1;
                }
            };
        }
    };
}

final class After
{
}
