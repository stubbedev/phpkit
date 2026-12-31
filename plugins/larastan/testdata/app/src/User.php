<?php

namespace App;

/** @phpstan-type view-string int */
final class User
{
    /** @param view-string $own */
    public function own(int $own): int
    {
        return $own;
    }
}
