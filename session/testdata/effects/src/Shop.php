<?php

namespace App;

interface Writer
{
    public function write(string $text): void;
}

final class Console implements Writer
{
    public function write(string $text): void { echo $text; }
}

final class File implements Writer
{
    public function __construct(private string $path) {}

    public function write(string $text): void { file_put_contents($this->path, $text); }
}

interface Alone
{
    public function run(): void;
}

class Shop
{
    private int $total = 0;

    /** @var list<string> */
    private array $items = [];

    public string $title {
        get => 'Shop of ' . $this->owner();
        set { $this->items[] = $value; }
    }

    public function __construct(private Writer $writer)
    {
        $this->total = 1;
    }

    public function tax(int $price): float { return round($price * 0.25, 2); }

    public function total(): int { return $this->total; }

    public function add(string $item, int $price): void
    {
        $this->items[] = $item;
        $this->total += (int) $this->tax($price);
    }

    public function report(): void { $this->writer->write("total {$this->total()}"); }

    public function make(): self
    {
        $shop = new self(new Console());

        return $shop;
    }

    public function made(): self
    {
        $shop = new self(new Console());
        $shop->add('a', 1);

        return $shop;
    }

    public function sorted(): int
    {
        $by = fn(int $x): int => $x + $this->total;
        $twice = function (int $x): int { echo $x; return $x; };

        return $by(2);
    }

    public function titled(): string { return $this->title; }

    public function retitle(): void { $this->title = 'x'; }

    public function alone(Alone $a): void { $a->run(); }

    public function dynamic(string $f): void { $f(); }

    public function shares(): int
    {
        static $n = 0;

        return $n++ + count($_GET);
    }

    public function fails(): never { throw new \LogicException(strtoupper('no')); }

    public function stops(): never { exit(1); }

    public function loops(int $n): int { return $n > 0 ? $this->loops($n - 1) : \time(); }

    public function text(int $n): string { return implode(',', array_reverse([$n, abs($n)])); }

    protected function owner(): string { return 'me'; }
}

final class Branch extends Shop
{
    protected function owner(): string { return (string) getenv('OWNER'); }
}

function plain(int $a): int { return $a + Pure::twice($a); }

function configured(): mixed { return require __DIR__ . '/settings.php'; }

function included(string $file): mixed { return include $file; }

function greets(Shop $shop): void { include_once __DIR__ . '/greeting.php'; }

final class Pure
{
    public static function twice(int $x): int { return max($x, 2) * 2; }
}
