<?php

namespace Narrowing;

final class Registry
{
    /** @var array<string, \stdClass> */
    private array $items = [];

    /** @var array<array<string, mixed>> */
    private array $overrides = [];

    public function first(): ?\stdClass
    {
        return $this->items ? reset($this->items) : null;
    }

    /**
     * @return array<string, mixed>
     */
    public function lastOverride(): array
    {
        return count($this->overrides) ? array_last($this->overrides) : [];
    }
}

/**
 * @return list<int>
 */
function bounds(int $to): array
{
    $output = [];
    for ($lower = 0; $lower < $to; $lower++) {
        $output[] = [$lower, $lower + 1];
    }
    $widths = [];
    if ($output !== [] && end($output)[1] < $to) {
        $widths[] = end($output)[0];
    }
    return $widths;
}

function path(string $uri): string
{
    $components = parse_url($uri);
    if ($components === false) {
        return '';
    }
    if ('' === $path = $components['path'] ?? '') {
        $components['path'] = '/';
    }
    return $components['path'];
}

function patched(string $code, int $at): string
{
    $code[$at] = '%';
    return $code;
}

/**
 * @param array<mixed> $widths
 * @return list<mixed>
 */
function appended(array $widths): array
{
    $list = [];
    foreach ($widths as $width) {
        $list[] = $width;
    }
    return $list;
}

function lastLine(string $text): string
{
    $lines = explode("\n", $text);
    return end($lines) . array_shift($lines);
}

/**
 * @param array<int, string> $map
 */
function takesMap(array $map): void
{
}

/**
 * @param array{radius?: int, omission?: string} $options
 */
function takesOptions(array $options): void
{
}

function plainArrays(array $values): void
{
    takesMap($values);
    takesOptions($values);
}

function correlated(string $text): string
{
    $result = preg_match('/\A(\w+)\z/', $text, $matches);
    assert($result === 1);
    return $matches[1];
}

function looselyCompared(string $text): string
{
    if (1 == preg_match('/MSIE (.*?);/i', $text, $match)) {
        return $match[0];
    }
    return '';
}

function strictlyCompared(mixed $value): string
{
    if (is_string($value) === true) {
        return $value;
    }
    if (false === is_int($value)) {
        return '';
    }
    return (string) $value;
}

function truthyMatches(string $via): string
{
    preg_match('~^(HTTP/)?([1-9]\.[0-9])\b~', $via, $matches);
    if ($matches) {
        return 'HTTP/' . $matches[2];
    }
    return '';
}

final class Option
{
    private ?string $shortcut = null;

    public function getShortcut(): ?string
    {
        return $this->shortcut;
    }

    public function withPrefix(string $prefix): string
    {
        return null !== $this->getShortcut() ? $prefix . $this->getShortcut() : $prefix;
    }
}

function shortcuts(Option $option): string
{
    if (null !== $option->getShortcut()) {
        return str_replace('|', '|-', $option->getShortcut());
    }
    return '';
}

final class Request
{
    public ?Request $previous = null;

    public function accepts(): bool
    {
        return true;
    }

    public function psr(): Request
    {
        return $this;
    }

    public function method(): string
    {
        return '';
    }
}

function nullsafe(?Request $request, mixed $value): string
{
    if ($request?->accepts()) {
        return $request->method();
    }
    if ($request?->previous) {
        return $request->method();
    }
    if (($assigned = $value) instanceof Request && $assigned->accepts()) {
        return $assigned->method();
    }
    return $request?->psr()->method() ?? '';
}

final class Generator
{
    /** @var callable|int */
    private $count;

    /**
     * @param callable|int $count
     */
    public function __construct($count)
    {
        $this->count = $count;
    }

    public function count(): int
    {
        if (is_callable($count = $this->count)) {
            $this->count = $count();
        }
        return $this->count;
    }

    /**
     * @param array<int, Generator|\stdClass> $items
     */
    public function each(array $items): void
    {
        foreach ($items as $item) {
            if ($item instanceof static) {
                $item->count();
            }
        }
    }
}

/**
 * @param list<callable(string): void> $autoloaders
 */
function autoloaders(array $autoloaders): int
{
    $found = 0;
    foreach ($autoloaders as $autoloader) {
        if ($autoloader instanceof \Closure) {
            $found++;
        } elseif (is_string($autoloader)) {
            $found += 2;
        }
    }
    return $found;
}

/**
 * @param list<string>|null $argv
 */
function arguments(?array $argv = null): int
{
    $argv ??= $_SERVER['argv'] ?? [];
    $count = 0;
    foreach ($argv as $argument) {
        if (!is_scalar($argument) && !$argument instanceof \Stringable) {
            return -1;
        }
        $count++;
    }
    return $count;
}

/**
 * @param list<string> $items
 * @return int<0, max>
 */
function counted(array $items): int
{
    $count = 0;
    foreach ($items as $item) {
        ++$count;
    }
    return $count;
}

/**
 * @param resource $stream
 */
function display($stream, bool $normalize): string
{
    $display = stream_get_contents($stream);
    if ($normalize) {
        $display = str_replace(PHP_EOL, "\n", $display);
    }
    return $display;
}

function buffered(): string
{
    ob_start();
    echo 'text';
    return ob_get_clean();
}

function encoded(mixed $value, int $options): string
{
    return json_encode($value, $options | JSON_THROW_ON_ERROR);
}

/**
 * @param string[] $aliases
 * @return string[]
 */
function aliases(iterable $aliases): array
{
    $list = [];
    foreach ($aliases as $alias) {
        $list[] = $alias;
    }
    return \is_array($aliases) ? $aliases : $list;
}

/**
 * @param resource $stream
 */
function stream($stream): bool
{
    return \is_resource($stream) && 'stream' === get_resource_type($stream);
}

/**
 * @implements \IteratorAggregate<Node>
 */
final class Node implements \IteratorAggregate
{
    /**
     * @return \Traversable<int, Node>
     */
    public function getIterator(): \Traversable
    {
        yield $this;
    }
}

/**
 * @param \RecursiveIterator<int, string> $iterator
 */
function rendered(\RecursiveIterator $iterator): int
{
    $length = 0;
    foreach (new \RecursiveTreeIterator($iterator) as $line) {
        $length += strlen($line);
    }
    return $length;
}

final class Tapped
{
    /**
     * @return $this
     */
    public function merge(): static
    {
        return tapped($this, function (Tapped $tapped): void {
        });
    }
}

/**
 * @template TValue
 * @param TValue $value
 * @param callable(TValue): mixed $callback
 * @return TValue
 */
function tapped($value, callable $callback)
{
    $callback($value);
    return $value;
}

class Interaction
{
    public ?string $method = null;

    public static function tryFrom(?Interaction $found): ?self
    {
        /** @var self|null $self */
        if (!$self = $found) {
            return null;
        }
        $self->method = 'interact';
        return $self;
    }
}

final class Alias
{
    public function id(): string
    {
        return '';
    }
}

/** @param array<string, Alias> $aliases */
function coalescedAssignment(array $aliases): string
{
    if (null !== $alias = $aliases['primary'] ?? null) {
        return $alias->id();
    }
    return '';
}

/** @param array<string> $paths */
function localeKeys(array $paths): string
{
    $quoted = '';
    foreach ($paths as $locale => $path) {
        if (0 !== $locale) {
            $quoted .= preg_quote($locale);
        }
        $quoted .= preg_quote($locale);
    }
    return $quoted;
}

function nextFormat(int $ms): int
{
    $formats = [[1, 'ms'], [1000, 's'], [60000, 'min']];
    $total = 0;
    foreach ($formats as $index => $format) {
        $total += isset($formats[$index + 1]) ? $ms % $formats[$index + 1][0] : $format[0];
    }
    return $total;
}

final class Spaced
{
    private ?\stdClass $item = null;

    /** @var array<string, ?\stdClass> */
    private array $items = [];

    /** @var array<int, ?\stdClass> */
    private array $list = [];

    public function item(): \stdClass
    {
        if ($this -> item === null) {
            throw new \LogicException();
        }
        return $this->item;
    }

    public function entry(string $key): \stdClass
    {
        if (!isset($this -> items[ $key ])) {
            throw new \LogicException();
        }
        return $this->items[$key];
    }

    public function next(int $index): \stdClass
    {
        if (!isset($this->list[$index+1])) {
            throw new \LogicException();
        }
        return $this->list[$index + 1];
    }
}
