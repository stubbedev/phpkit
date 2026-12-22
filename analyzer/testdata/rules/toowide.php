<?php

namespace Rules\TooWide;

trait Writes
{
    public function write(): void
    {
        $this->shared = 'text';
    }
}

final class Properties
{
    use Writes;

    private int|string $number = 1;
    private int|string $either = 1;
    private ?string $shared = null;
    private bool $always = true;
    private bool $flag = true;
    /** @var bool */
    private $documented = false;
    private static ?int $count = null;
    private static int|float $ratio = 1;
    /** @var \Missing\Client|null */
    private $client = null;
    private int|null $listed = 1;
    private int|null $stepped = null;

    public function set(string $value): void
    {
        $this->either = $value;
        $this->flag = false;
        self::$ratio = 1.5;
        [$this->listed] = [2];
        $this->stepped++;
    }
}

final class Dynamic
{
    private ?string $value = null;

    public function set(string $name, string $value): void
    {
        $this->$name = $value;
    }
}

final class MaybeNull
{
    private ?string $value = null;
    private ?self $next = null;

    public function set(?self $other): void
    {
        $other->value = null;
    }
}

final class OtherReceiver
{
    private ?string $value = null;

    public function set(object $other, self $same): void
    {
        $other->value = 'x';
        $same->value = null;
    }
}

class Returns
{
    public function open(): ?string
    {
        return null;
    }

    final public function sealed(): ?string
    {
        return null;
    }

    private function hidden(): bool
    {
        return true;
    }

    public function calls(): bool
    {
        return $this->hidden();
    }
}

function calledClass(): string|false
{
    return get_called_class();
}

/** @param int<0, 9> $small */
function powers(int $base, int $small): bool
{
    if ($base < 1) {
        $square = $base ** 2;
        return !is_int($square);
    }
    if ($small ** 2 > 81) {
        return false;
    }
    if (3 ** $small < 1) {
        return false;
    }
    if ((-$small) ** 3 > 0) {
        return false;
    }
    $power = $small ** $base;
    return !is_int($power);
}

$closure = function (): ?int { return 1; };
$arrow = fn (): int|string => 1;
