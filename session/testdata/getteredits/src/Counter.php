<?php

namespace Shop;

final class Counter
{
    private int $counted = 0;

    public function count(): int
    {
        return $this->current();
    }

    private function current(): int
    {
        return ++$this->counted;
    }
}
