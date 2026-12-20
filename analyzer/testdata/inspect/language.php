<?php

namespace Inspect\Language;

enum Status: int
{
    case On = 1;
    case Off = 0;

    public function label(): string
    {
        return match ($this) {
            self::On => 'on',
            self::Off => 'off',
        };
    }
}

function features(Status $status, string $text): void
{
    $from = Status::from(1);
    $tried = Status::tryFrom(5);
    $cases = Status::cases();
    $name = $status->name;
    $value = $status->value;
    $onName = Status::On->name;
    $length = strlen(...);
    $label = $status->label(...);
    $spread = [...['a' => 1], ...['b' => 'x'], ...[3, 4]];
    $overwritten = ['a' => 1, 'b' => 2, ...['a' => 'x']];
    $piped = $text |> strlen(...);
}
