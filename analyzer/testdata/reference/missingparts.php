<?php

namespace MissingParts;

use Nowhere\A;
use Nowhere\B;

class Known
{
    public int $count = 1;

    public function size(): int
    {
        return 1;
    }
}

class Bare
{
}

function parts(Known $known, Bare $bare): void
{
    if ($known instanceof A || $known instanceof B) {
        echo $known->size();
        $known->missing();
        echo $known->count;
        $known->absent = 1;
    }
    $either = $known instanceof A ? $known : $bare;
    echo $either->size();
    $either->absent = 1;
}
