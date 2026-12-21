<?php

namespace Bodies;

class Indirect extends Setters
{
    private array $items = [];

    public function keyword(): void
    {
        parent::plain(null);
    }

    public function byName(): void
    {
        Setters::plain(null);
    }

    public function otherClass(): void
    {
        Context::plain();
    }

    public function closure(): \Closure
    {
        return fn () => parent::plain(null);
    }

    public function argument(): void
    {
        sort($this->items);
    }

    public function offset(): void
    {
        sort($this->items['a']);
    }

    public function reference(): void
    {
        $items = &$this->items;
        $items[] = 1;
    }

    public function item(): void
    {
        $items = [&$this->items];
        $items[0][] = 1;
    }

    public function loop(): void
    {
        foreach ($this->items as &$item) {
            $item = 1;
        }
    }

    public function read(): array
    {
        $items = $this->items;
        foreach ($this->items as $item) {
            $items[] = $item;
        }

        return [$items, $this->items];
    }

    public function target(): void
    {
        foreach ([[]] as $this->items) {
        }
    }

    public function key(): void
    {
        foreach ([1] as $this->items['key'] => $item) {
        }
    }
}

trait Indirectly
{
    public function keyword(): void
    {
        parent::plain(null);
    }
}
