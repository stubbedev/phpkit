<?php

namespace SteppedGenerators;

/** @return \Generator<int, int> */
function gen(): \Generator
{
    yield 1;
    yield 2;
}

final class Stepped
{
    /** @var \Generator<int, int> */
    private \Generator $g;

    public function __construct()
    {
        $this->g = gen();
    }

    public function next(): ?int
    {
        $this->g->next();

        return $this->g->current();
    }
}

final class Rewound
{
    /** @var \Generator<int, int> */
    private \Generator $g;

    public function __construct()
    {
        $this->g = gen();
    }

    public function next(): void
    {
        $this->g->next();
    }

    /** @return list<int> */
    public function all(): array
    {
        $all = iterator_to_array($this->g, false);
        $this->g = gen();

        return $all;
    }
}
