<?php

namespace Shop;

final class Shift
{
    public function end(Till $till)
    {
        $counted = $till->counted();
        $rate = $till->rate();
        if (!$till->isOpen()) {
            return $counted;
        }
        $till->close();
        $open = $till->isOpen();

        return $open ? $rate : null;
    }
}
