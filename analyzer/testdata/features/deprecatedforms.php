<?php

final class Bag
{
    public int $known = 0;
}

#[AllowDynamicProperties]
class Open
{
}

final class Heir extends Open
{
}

final class Keeps
{
    public function __set(string $name, mixed $value): void
    {
    }
}

/** @param array<string, string> $names */
function forms(string $name, array $names, int $which): string
{
    $text = "${name} ${names['a']} {$name} $name {$names['a']}";
    $text .= <<<TEXT
        ${name} and {$name}
        TEXT;
    switch ($which) {
        case 1;
            return $text;
        case 2 ;
            return 'two';
        case 3:
            return 'three';
        default;
            return "{${'name'}}";
    }
}

function creates(): void
{
    $bag = new Bag();
    $bag->known = 1;
    $bag->added = 1;
    $bag->added = 2;
    $heir = new Heir();
    $heir->added = 1;
    $keeps = new Keeps();
    $keeps->added = 1;
    $plain = new stdClass();
    $plain->added = 1;
}

/**
 * @param array<string, int> $values
 * @return list<bool>
 */
function finds(array $values, ?string $key): array
{
    return [array_key_exists(null, $values), key_exists(null, $values), array_key_exists($key, $values), array_key_exists('', $values)];
}

/** @return list<list<string>> */
function parts(string $text): array
{
    foreach (str_split($text) as $part) {
        if ($part === '') {
            return [];
        }
    }
    return [str_split('ab'), mb_str_split($text)];
}

/** @param array<string, int> $values */
function older(string $name, array $values): string
{
    if (PHP_VERSION_ID < 80200) {
        $bag = new Bag();
        $bag->older = 1;
        return "${name}";
    }
    return array_key_exists('a', $values) ? $name : '';
}

final class Derived extends Elsewhere
{
    public function __construct()
    {
        $this->added = 1;
    }
}

trait Fills
{
    public function fill(): void
    {
        $this->filled = 1;
    }
}

final class Filled
{
    use Fills;
    public int $filled = 0;
}

function given(Countable $count): void
{
    $count->added = 1;
}

final class Hidden
{
    private string $path = '';
    private int $count = 0;
    /** @var list<int> */
    private array $items = [];
    private ?int $kept = null;

    public function path(): string
    {
        return $this->path;
    }
}

final class Reaches
{
    public function into(Hidden $hidden): void
    {
        (function (): void {
            $this->path = 'bound';
            $this->count++;
            $this->items[] = 1;
            $kept = &$this->kept;
        })->bindTo($hidden, $hidden)();
        $own = function (Bag $bag): void {
            $bag->further = 1;
        };
        $own(new Bag());
        $this->path = 'own';
    }
}
