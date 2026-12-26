<?php

namespace ReadBefore;

final class Filler
{
    public function look(Box $box): void
    {
        echo $box->held;
    }

    public function heldHere(Box $box): int
    {
        if ($box->held === null) {
            return 0;
        }
        $this->look($box);
        return $box->held;
    }
}
