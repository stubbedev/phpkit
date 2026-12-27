<?php

namespace Resting;

final class Reader
{
    public function read(bool &$go, Held $held): void
    {
        $go = true;
        echo $held->size;
        echo $go === true ? 'a' : 'b';
    }
}
