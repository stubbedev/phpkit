<?php

declare(strict_types=1);

namespace App;

final class User
{
    public function __construct(public string $last_name, int ...$ages)
    {
    }

    public function lastName(): string
    {
        return $this->last_name;
    }

    public static function make(string $last_name, bool $new = true): self
    {
        return new self($last_name, 1, 2);
    }
}

function hinted(User $user, mixed $any, ?User $other, callable $run, string $text): void
{
    $made = User::make($user->lastName());
    $made = User::make($user->last_name, false);
    $made = User::make('Doe', new: false);
    $unknown = $any;
    $user->lastName();
    $any->call(1);
    $run(1);
    $twice = array_map(fn ($one) => $one * 2, [1, 2]);
    $twice = array_map(function ($one /* ) */) use ($text): string { return $text . $one; }, ...[[1]]);
    $none = #[\Deprecated(message: 'x')] fn () => 'x';
    $length = \strlen(...);
    str_replace('a', 'b', $text);
    [$first, $second] = [1, 2];
    $text .= 'x';
}
