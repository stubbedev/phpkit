<?php

namespace App;

final class User
{
    public const LIMIT = USER_LIMIT;

    public string $name = '';

    public function __construct()
    {
    }

    public function userName(): string
    {
        return $this->name;
    }
}

interface Uses
{
}

enum UnderSizeError
{
    case User;
}
