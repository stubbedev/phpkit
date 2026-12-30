<?php

namespace App\Nested;

class Nested
{
    /** @return list<mixed> */
    public function both(): array
    {
        return [(new Unknown())->with(new DateTimeImmutable()), Missed::of(new DateTime())];
    }
}
