<?php

namespace Shop;

use Other\Base;

abstract class Item extends Base implements Priced
{
    use Rounds;

    public function price(): int
    {
        return $this->rounded(1.5);
    }
}
