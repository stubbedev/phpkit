<?php

namespace App\Implicit;

final class Names
{
    public function name(string $name): string
    {
        return $name;
    }

    /** @param list<string> $values */
    public function typed(array $values): string
    {
        return $this->name($values[0]);
    }

    /** @param array<int, mixed> $values */
    public function explicit(array $values): string
    {
        return $this->name($values[0]);
    }

    public function untyped($value): string
    {
        return $this->name($value);
    }

    public function decoded(string $json): string
    {
        $data = json_decode($json, true);
        return $this->name($data['name']);
    }
}
