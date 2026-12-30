<?php

declare(strict_types=1);

namespace App\Models;

use App\Support\Labels;

final class Admin extends User
{
    private const PREFIX = 'admin ';

    /**
     * @param list<string> $rights
     */
    public function __construct(string $name, int $age, private array $rights)
    {
        parent::__construct($name, $age);
    }

    public function describe(): string
    {
        return self::PREFIX . $this->labelled() . $this->shown();
    }

    /** The label by way of Labels. */
    public function labelled(): string
    {
        return (new Labels())->of($this);
    }

    private function shown(): string
    {
        return ' ' . $this->name . Level::Low->text();
    }

    public function rights(): string
    {
        return implode(',', $this->rights);
    }
}
