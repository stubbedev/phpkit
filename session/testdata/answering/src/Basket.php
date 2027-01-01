<?php

namespace Answering;

class Basket
{
    public ?string $label = null;
    public ?string $note = null;
    /** @var list<string> */
    private array $items = [];

    public function add(string $item): int
    {
        /* add */
        $this->items[] = $item;

        return \count($this->items);
    }

    public function names(): string
    {
        /* names */
        return 'basket';
    }

    public function clears(): int
    {
        /* clears */
        return 0;
    }

    public function repeats(int $times): int
    {
        /* repeats */
        return $times;
    }

    public function steps(): int
    {
        /* steps */
        return 1;
    }

    public function packs(): int
    {
        return 1;
    }

    public function lends(): int
    {
        return 1;
    }

    private function empties(): int
    {
        $this->note = null;

        return 1;
    }
}
