<?php

declare(strict_types=1);

namespace App\Models;

use App\Support\Labels;

class User
{
    /** The name to show. */
    protected string $name;

    private int $age;

    /** @var ?int */
    public $visits;

    public function __construct(string $name, int $age)
    {
        $this->name = $name;
        $this->age = $age;
    }

    public function label(): string
    {
        return $this->name . ' (' . $this->age . ')';
    }

    /**
     * @param string $word
     * @return string
     */
    public function greeting($word)
    {
        return $word . ' ' . (new Labels())->of($this);
    }
}
