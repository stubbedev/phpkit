<?php

namespace App\Things;

use App\Box;

final class Lid extends Cover
{
    /** @var list<Box> */
    public array $boxes = [];

    public function close(): int
    {
        return strlen('lid') + tight();
    }
}

class Cover
{
    public function shut(): void
    {
    }
}

function tight(): int
{
    return 1;
}
