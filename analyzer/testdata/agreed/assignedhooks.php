<?php

namespace Agreed\AssignedHooks;

final class Shout
{
    public string $text = '' {
        get => strtoupper($this->text);
    }

    public string $kept = '' {
        set(string $v) {
            $this->kept = trim($v);
            \Agreed\shown($this->kept);
        }
    }

    public string $virtual { get => $this->raw . '!'; set(string $v) { $this->raw = $v; } }

    private string $raw = '';

    public int $plain = 0;
}

/** @template T of Shout */
final class Holder
{
    /** @param T $held */
    public function __construct(private Shout $held) {}

    public function assigned(): void
    {
        $this->held->text = 'x';
        \Agreed\shown($this->held->text);
    }
}

function assigned(Shout $s): void
{
    $s->text = 'x';
    \Agreed\shown($s->text);
    if ($s->text === 'x') {
        echo 'as assigned';
    }
    $s->kept = ' z';
    \Agreed\shown($s->kept);
    $s->virtual = 'y';
    \Agreed\shown($s->virtual);
    $s->plain = 4;
    \Agreed\shown($s->plain);
}

final class Account
{
    /** @var list<string> */
    public array $tags = [] {
        set(array $tags) => array_values(array_unique($tags));
    }

    public ?string $email = null {
        set(?string $email) => $email === null ? null : strtolower($email);
    }

    public string $label { get => $this->email ?? 'none'; }

    public int $visits = 0 {
        set {
            if ($value < 0) {
                throw new \ValueError('negative');
            }
            $this->visits = $value;
        }
    }

    public function visit(): int
    {
        $this->visits = $this->visits + 1;

        return $this->visits;
    }

    public function rename(string $email): string
    {
        $this->email = $email;

        return $this->email ?? $this->label;
    }

    public function tag(string $tag): int
    {
        $this->tags = [...$this->tags, $tag];

        return count($this->tags);
    }
}

function visits(Account $a): string
{
    $a->visits = 3;
    $a->visits++;

    return $a->label . $a->visits;
}

function first(Account $a): ?string
{
    $a->tags = ['a', 'b'];

    return $a->tags[0] ?? null;
}
