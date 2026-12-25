<?php

namespace PrivatelyKept;

final class Reader
{
    /** @var resource */
    private $input;

    /** @param resource $input */
    public function __construct($input) { $this->input = $input; }

    public function line(): string
    {
        if (!isset($this->input)) {
            return '';
        }
        fwrite($this->input, 'x');
        return (string) fgets($this->input);
    }
}

class Closer
{
    /** @var resource */
    private $input;

    /** @param resource $input */
    public function __construct($input) { $this->input = $input; }

    public function close(): void { fclose($this->input); }
}

class Sharing
{
    /** @var resource */
    private $input;

    /** @param resource $input */
    public function __construct($input) { $this->input = $input; }

    /** @return resource */
    public function input() { return $this->input; }
}

class Open
{
    /** @var resource */
    protected $input;

    /** @param resource $input */
    public function __construct($input) { $this->input = $input; }
}

final class Binding
{
    /** @var resource */
    private $input;

    /** @param resource $input */
    public function __construct($input) { $this->input = $input; }

    public function later(): \Closure { return function (): void { fclose($this->input); }; }
}

trait Closes
{
    public function shut(): void { fclose($this->input); }
}

final class Traited
{
    use Closes;

    /** @var resource */
    private $input;

    /** @param resource $input */
    public function __construct($input) { $this->input = $input; }
}

final class Named
{
    /** @var resource */
    private $input;

    /** @param resource $input */
    public function __construct($input) { $this->input = $input; }

    public function read(string $name): mixed { return $this->{$name}; }
}

final class Nullsafe
{
    /** @param resource $input */
    public function __construct(private $input) {}

    public static function shut(?self $other): void
    {
        $input = $other?->input;
        if ($input !== null) {
            fclose($input);
        }
    }
}

trait Keeps
{
    /** @var resource */
    private $input;

    /** @param resource $input */
    public function __construct($input) { $this->input = $input; }
}

final class Keeping
{
    use Keeps;

    public function shut(): void { fclose($this->input); }
}

final class Peeking
{
    /** @param \Generator<int, int> $items */
    public function __construct(private \Generator $items) {}

    public function first(): ?int { return $this->items->valid() ? $this->items->current() : null; }
}

final class Walking
{
    /** @param \Generator<int, int> $items */
    public function __construct(private \Generator $items) {}

    public function all(): void
    {
        foreach ($this->items as $item) {
            echo $item;
        }
    }
}

/** @return \Generator<int, int> */
function numbers(): \Generator
{
    yield 1;
}

/** @param \Generator<int, int> $items */
function spend(\Generator $items): void
{
    foreach ($items as $item) {
        echo $item;
    }
}

/** @param resource $h */
function reader($h): void { $r = new Reader($h); echo $r->line(); fwrite($h, 'x'); }
/** @param resource $h */
function closer($h): void { $r = new Closer($h); $r->close(); fwrite($h, 'x'); }
/** @param resource $h */
function sharing($h): void { $r = new Sharing($h); fclose($r->input()); fwrite($h, 'x'); }
/** @param resource $h */
function open($h): void { $r = new Open($h); fwrite($h, get_class($r)); }
/** @param resource $h */
function binding($h): void { $r = new Binding($h); $r->later()(); fwrite($h, 'x'); }
/** @param resource $h */
function traited($h): void { $r = new Traited($h); $r->shut(); fwrite($h, 'x'); }
/** @param resource $h */
function named($h): void { $r = new Named($h); $i = $r->read('input'); if (is_resource($i)) { fclose($i); } fwrite($h, 'x'); }
function peeking(): void { $g = numbers(); $p = new Peeking($g); echo $p->first(); spend($g); }
function walking(): void { $g = numbers(); $p = new Walking($g); $p->all(); spend($g); }
/** @param resource $h */
function nullsafe($h): void { $r = new Nullsafe($h); Nullsafe::shut($r); fwrite($h, 'x'); }
/** @param resource $h */
function keeping($h): void { $r = new Keeping($h); $r->shut(); fwrite($h, 'x'); }
