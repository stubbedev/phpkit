<?php

namespace Shop\Sub;

use Shop\Priced;

enum Cover: int implements Priced
{
    case Hard = 1;

    public function price(): int
    {
        return $this->value;
    }
}
