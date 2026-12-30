<?php

namespace App;

use App\Things\Lid;
use Vendor\Crate;

class Box implements \Countable
{
    public string $label = '';

    public function __construct(private int $width, Lid $lid)
    {
    }

    public function count(): int
    {
        return $this->width;
    }

    public function open(?Crate $crate): int
    {
        $wide = $this->width;
        $narrow = 1;
        $each = array_map(fn (int $item): int => $item + $narrow, [$wide]);
        $later = function () use ($narrow): int {
            $own = 2;

            return $narrow + $own;
        };

        return count($each) + $later() + count(compact('wide'));
    }
}
