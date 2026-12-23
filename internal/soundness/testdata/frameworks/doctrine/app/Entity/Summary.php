<?php

namespace App\Entity;

final readonly class Summary
{
    public function __construct(public int $id, public string $email)
    {
    }
}
