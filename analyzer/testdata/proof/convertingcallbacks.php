<?php

namespace ConvertingCallbacks;

/** @implements \ArrayAccess<mixed, mixed> */
final class Writer implements \ArrayAccess, \Stringable
{
    /** @param \Closure(): array{k: int} $later */
    public function __construct(private \Closure $later) {}

    private function write(): int { $copy = ($this->later)(); $copy['k'] = 5; return $copy['k']; }

    public function __toString(): string { $this->write(); return 'a'; }
    public function offsetGet(mixed $o): mixed { $this->write(); return 1; }
    public function offsetExists(mixed $o): bool { $this->write(); return true; }
    public function offsetSet(mixed $o, mixed $v): void { $this->write(); }
    public function offsetUnset(mixed $o): void { $this->write(); }
    public function __invoke(mixed $x): int { $this->write(); return 1; }
}

/** @return array{bool, bool, bool} */
function compared(): array
{
    $b = ['k' => 1];
    $r = &$b['k'];
    $later = fn (): array => $b;
    $o = new Writer($later);
    $r = 1;
    $made = array_map(fn ($x) => $x == 'a', [$o]);

    return [$r === 1, $b['k'] === 1, $made === null];
}

/** @return array{bool, bool, bool} */
function comparedWithin(): array
{
    $b = ['k' => 1];
    $r = &$b['k'];
    $later = fn (): array => $b;
    $o = new Writer($later);
    $r = 1;
    $made = array_map(fn ($x) => [$x] == ['a'], [$o]);

    return [$r === 1, $b['k'] === 1, $made === null];
}

/** @return array{bool, bool, bool} */
function offsetRead(): array
{
    $b = ['k' => 1];
    $r = &$b['k'];
    $later = fn (): array => $b;
    $o = new Writer($later);
    $r = 1;
    $made = array_map(fn ($x) => $x['k'], [$o]);

    return [$r === 1, $b['k'] === 1, $made === null];
}

/** @return array{bool, bool, bool} */
function piped(): array
{
    $b = ['k' => 1];
    $r = &$b['k'];
    $later = fn (): array => $b;
    $o = new Writer($later);
    $r = 1;
    $made = array_map(fn ($x) => $x |> $o, [1]);

    return [$r === 1, $b['k'] === 1, $made === null];
}

/** @return array{bool, bool, bool} */
function returnedAsText(): array
{
    $b = ['k' => 1];
    $r = &$b['k'];
    $later = fn (): array => $b;
    $o = new Writer($later);
    $r = 1;
    $made = array_map(fn ($x): string => $x, [$o]);

    return [$r === 1, $b['k'] === 1, $made === null];
}

/** @return array{bool, bool, bool} */
function takenAsText(): array
{
    $b = ['k' => 1];
    $r = &$b['k'];
    $later = fn (): array => $b;
    $o = new Writer($later);
    $r = 1;
    $made = array_map(fn (?string $x) => 1, [$o]);

    return [$r === 1, $b['k'] === 1, $made === null];
}

/** @return array{bool, bool, bool} */
function filtered(): array
{
    $b = ['k' => 1];
    $r = &$b['k'];
    $later = fn (): array => $b;
    $o = new Writer($later);
    $r = 1;
    $made = array_filter([$o], fn ($x) => $x == 'a');

    return [$r === 1, $b['k'] === 1, $made === null];
}

/** @return array{bool, bool, bool} */
function resultAsText(): array
{
    $b = ['k' => 1];
    $r = &$b['k'];
    $later = fn (): array => $b;
    $o = new Writer($later);
    $r = 1;
    $made = preg_replace_callback('/a/', fn ($m) => $o, 'a');

    return [$r === 1, $b['k'] === 1, $made === null];
}

/** @return array{bool, bool, bool} */
function capturedOffsetRead(): array
{
    $b = ['k' => 1];
    $r = &$b['k'];
    $later = fn (): array => $b;
    $o = new Writer($later);
    $r = 1;
    $made = array_map(function ($x) use ($o) { return $o['k']; }, [1]);

    return [$r === 1, $b['k'] === 1, $made === null];
}

/** @return array{bool, bool, bool} */
function identical(): array
{
    $b = ['k' => 1];
    $r = &$b['k'];
    $later = fn (): array => $b;
    $o = new Writer($later);
    $r = 1;
    $made = array_map(fn ($x) => $x === 'a', [$o]);

    return [$r === 1, $b['k'] === 1, $made === null];
}

/** @return array{bool, bool, bool} */
function putInArray(): array
{
    $b = ['k' => 1];
    $r = &$b['k'];
    $later = fn (): array => $b;
    $o = new Writer($later);
    $r = 1;
    $made = array_map(fn ($x) => [$x, 1], [$o]);

    return [$r === 1, $b['k'] === 1, $made === null];
}

echo json_encode([compared(), comparedWithin(), offsetRead(), piped(), returnedAsText(), takenAsText(), filtered(), resultAsText(), capturedOffsetRead(), identical(), putInArray()]), "\n";
