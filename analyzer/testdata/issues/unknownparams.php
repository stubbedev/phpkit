<?php

namespace App\UnknownParams;

use Vendor\Absent\Client;

final class Repository
{
    public function __construct(
        private string $table,
        Client $client,
    ) {
    }

    public function table(): string
    {
        return $this->table;
    }
}
