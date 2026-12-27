<?php

namespace Resting;

final class Counted
{
    private $count = 1;
    private $total = 1;

    public function count(): void
    {
        $count = $this->count;
        echo $count;
    }

    public function total(object $by): void
    {
        $by->take($this->total);
        $total = $this->total;
        echo $total;
    }
}
