<?php

namespace App;

final class Clerk
{
    public function sells(Till $till): int
    {
        return $till->total(new Special());
    }
}
