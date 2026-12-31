<?php

declare(strict_types=1);

namespace App\IncludedCode;

final class Declares
{
    public function writes(string $name): int
    {
        $kept = 2;
        $$name = 3;

        return $kept;
    }
}
