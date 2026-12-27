<?php

namespace HandedOut;

final class Switchboard
{
    /** @var int */
    private $count = 1;

    /** @var array<int, int> */
    private $lines = [1];

    /** @var int */
    private static $boards = 1;

    public static function &boards(): int
    {
        return self::$boards;
    }

    public static function added(callable $change): string
    {
        if (self::$boards !== 1) {
            return 'before';
        }
        $change();
        return self::$boards === 1 ? 'same' : 'changed';
    }

    /** @var ?string */
    private $label = null;

    private bool $ringing = false;

    public function &label(): ?string
    {
        return $this->label;
    }

    public function &ringing(): bool
    {
        return $this->ringing;
    }

    public function &count(): int
    {
        return $this->count;
    }

    public function &line(): int
    {
        return $this->lines[0];
    }

    public function changed(callable $change): string
    {
        if ($this->count !== 1) {
            return 'before';
        }
        $change();
        return $this->count === 1 ? 'same' : 'changed';
    }

    public function rewired(callable $change): string
    {
        if ($this->lines !== [1]) {
            return 'before';
        }
        $change();
        return $this->lines === [1] ? 'same' : 'changed';
    }
}

final class Holder
{
    /** @var array<int, mixed> */
    private array $held = [];

    public function hold(mixed &$value): void
    {
        $this->held[0] = &$value;
    }

    public function change(mixed $value): void
    {
        $this->held[0] = $value;
    }
}

function held(Switchboard $board, Holder $holder): bool
{
    $count = &$board->count();
    $count = 1;
    $holder->hold($count);
    $holder->change(2);
    return $count === 1;
}

$board = new Switchboard();
$holder = new Holder();
$holder->hold($board->count());
echo $board->changed(function () use ($holder): void {
    $holder->change(2);
}), "\n";
$holder->hold($board->line());
echo $board->rewired(function () use ($holder): void {
    $holder->change(2);
}), "\n";
echo held($board, $holder) ? 'same' : 'changed', "\n";
$holder->hold(Switchboard::boards());
echo Switchboard::added(function () use ($holder): void {
    $holder->change(2);
}), "\n";
$label = &$board->label();
$label = 'changed';
$ringing = &$board->ringing();
$ringing = true;
echo $board->label(), $board->ringing() ? ' ringing' : '', "\n";
