<?php

declare(strict_types=1);

namespace App;

use App\Shapes\Shape;
use DateTime;

final class Imports
{
    public function kind(Kind $kind, Shape $shape): ?DateTimeImmutable
    {
        echo $kind->name(), $shape::class, wrapped('text'), WIDTH;

        return new DateTimeImmutable() < new DateTime() ? null : new DateTimeImmutable();
    }
}
