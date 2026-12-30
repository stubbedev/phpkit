<?php

declare(strict_types=1);

namespace App\Models;

enum Level: int
{
    case Low = 1;
    case Middle = 2;
    case High = 3;

    public function text(): string
    {
        return 'level ' . $this->value;
    }
}
