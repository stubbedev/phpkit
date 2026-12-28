<?php

namespace Shape;

trait Counts
{
    private int $count = 0;

    public function next(): int
    {
        return ++$this->count + $this->more();
    }

    private function more(): int
    {
        return $this->hidden();
    }
}
