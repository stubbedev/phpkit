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

final class Appending
{
    /** @var list<string>|null */
    public ?array $names = null;

    /** @param list<string> $given */
    public function collect(array $given): void
    {
        $this->names = [];
        foreach ($given as $name) {
            $this->names[] = $name;
        }
        $collected = $this->names;
    }
}

final class Optional
{
    public function pattern(): ?string
    {
        return null;
    }

    public function used(): void
    {
        if ($this->pattern()) {
            $pattern = $this->pattern();
        }
    }
}

/** @param array<int, string> $rows */
function nestedWrites(array $rows): void
{
    $grouped = [];
    foreach ($rows as $line => $row) {
        $grouped[$line + 1]['row'] = $row;
    }
    $written = $grouped;
}

final class Named
{
    public function name(): ?string
    {
        return null;
    }
}

/** @param array<Named> $all */
function matchedNames(array $all): void
{
    foreach ($all as $key => $named) {
        if ($named->name() === $key) {
            $matched = $named->name();
            $matchedKey = $key;
        }
    }
}

/** @param list<string>|false $words */
function vivified(array|false $words, int $at): void
{
    $words[$at] = 'word';
    $written = $words;
}

/** @param list<string>|false $words */
function laterIterations(array|false $words, int $count): void
{
    for ($i = 0; $i < $count; $i++) {
        if ($i !== 0) {
            $previous = $words;
        }
        $words[$i] = 'word';
    }
}

/** @param string|list<string> $needles */
function castToArray(string|array $needles, ?int $count, mixed $anything): void
{
    $needleList = (array) $needles;
    $countList = (array) $count;
    $anythingList = (array) $anything;
}

/** @param list<string|array{int, string, int}> $tokens */
function nestedElementWrite(array $tokens, int $at, string $text): void
{
    $tokens[$at][1] = $text;
    $written = $tokens;
}

/** @param list<array{int, string}> $pairs */
function destructuredNullable(array $pairs): void
{
    [$position, $name] = array_pop($pairs);
    $named = [$position => $name];
}

function alwaysThrowing(): void
{
    $fail = function (string $message) {
        throw new \RuntimeException($message);
    };
}

final class LoadedTable
{
    private static array $rows;

    public static function rows(string $path): int
    {
        self::$rows ??= require $path;
        return count(self::$rows);
    }
}

final class DelayedJobs
{
    public function delayOf(object $job): ?int
    {
        return null;
    }

    public function attributeOf(object $job): mixed
    {
        return $job;
    }

    public function queue(mixed $job): void
    {
        $delay = is_object($job) ? $this->attributeOf($job) : null;
        if (isset($delay)) {
            $queued = $job;
        }
    }

    public function dispatch(mixed $job): void
    {
        $delay = is_object($job) ? $this->delayOf($job) : null;
        if ($delay !== null) {
            $delayed = $job;
        }
    }
}

/** @param array{flags?: int} $options */
function legacyFlags(array $options): int
{
    return $options['flags'] ?? $options['type'] ?? 0;
}

function caseClass(\BackedEnum $case): string
{
    $class = null;
    $class ??= $case::class;
    return $class;
}

/**
 * @template T of \BackedEnum
 * @param T $case
 * @return class-string<T>
 */
function templateCaseClass(\BackedEnum $case): string
{
    return $case::class;
}

/** @param array<string, list<int>> $lists */
function writtenOffsets(array $lists, string $key): void
{
    $lists[$key] = [3, 1];
    $written = $lists[$key];
    $lists[$key][] = 2;
    sort($lists[$key]);
    $sorted = $lists[$key];
    unset($lists[$key]);
    $removed = $lists[$key] ?? [];
}

/** @param array<string, int> $counts */
function steppedOffsets(array $counts, string $key): void
{
    $counts[$key] = 5;
    $counts[$key]++;
    $stepped = $counts[$key];
}

function mixedSums(mixed $value, int $count, float $ratio): void
{
    $sum = $value + $count;
    $scaled = $value * $ratio;
    $both = $value + $value;
    $remainder = $value % $count;
    $shifted = $sum - 1;
    $positive = $sum > 0 ? $sum : 0;
}

final class ColorModes
{
    private static ?\stdClass $mode = null;

    public static function set(\stdClass $mode): void
    {
        self::$mode = $mode;
    }

    public static function get(): ?\stdClass
    {
        if (null !== self::$mode) {
            return self::$mode;
        }
        $before = self::$mode;
        self::set(new \stdClass());
        return self::$mode;
    }
}

final class TaggedTokens
{
    /** @param list<string> $parts */
    public function lastVariable(array $parts, bool $text, string $name): string
    {
        $tokens = [];
        foreach ($parts as $part) {
            if ($text) {
                $tokens[] = ['text', $part];
            } elseif ($part === '') {
                $tokens[] = ['variable', $part, $name, $name, false, true];
            } else {
                $tokens[] = ['variable', $part, $name, $name];
            }
        }
        for ($i = \count($tokens) - 1; $i >= 0; --$i) {
            $token = $tokens[$i];
            if ('variable' === $token[0] && !($token[5] ?? false)) {
                return $token[3];
            }
        }
        return $name;
    }
}

final class HostMatches
{
    /** @param list<array{mixed, mixed}> $routes */
    public function match(array $routes, string $host): mixed
    {
        foreach ($routes as [$route, $requiredHost]) {
            if (!$requiredHost) {
                continue;
            }
            if ('{' !== $requiredHost[0] ? $requiredHost !== $host : !preg_match($requiredHost, $host, $hostMatches)) {
                continue;
            }
            $first = $requiredHost[0];
            if ('{' === $requiredHost[0] && $hostMatches) {
                return [$route, $hostMatches];
            }
        }
        return null;
    }
}

function cloned(mixed $value, \stdClass|int $either): void
{
    $copy = clone $value;
    $object = clone $either;
}

/** @param array<string, int> $counts */
function keyExists(array $counts, string $key): void
{
    if (array_key_exists($key, $counts)) {
        $found = $counts;
    }
}

/** @param list<mixed> $rows */
function literalOffsetWrites(array $rows): void
{
    foreach ($rows as $row) {
        $row['items'] = [1, 2];
        $items = $row['items'];
    }
}

/**
 * @template T of \BackedEnum
 * @param class-string<T> $enum
 */
function enumCases(string $enum): void
{
    $cases = $enum::cases();
}

function steppedPair(): void
{
    $pair = [0, 0];
    $pair[1]++;
    $stepped = $pair;
}

/** @template TValue */
final class Bag
{
    /** @param list<TValue> $items */
    public function __construct(private array $items)
    {
    }

    /**
     * @template TInitial
     * @template TResult
     * @param callable(TInitial|TResult, TValue): TResult $callback
     * @param TInitial $initial
     * @return TInitial|TResult
     */
    public function reduce(callable $callback, mixed $initial = null): mixed
    {
        $result = $initial;
        foreach ($this->items as $item) {
            $result = $callback($result, $item);
        }
        return $result;
    }
}

/** @param Bag<int> $bag */
function counted(Bag $bag): void
{
    $counts = $bag->reduce(static function ($carry, $value) {
        $carry[1]++;
        return $carry;
    }, [0, 0]);
}

function sentClosure(string $text): void
{
    $callback = static function ($matches) {
        return $matches[0];
    };
    preg_replace_callback('/a/', $callback, $text);
}

/** @param list<int> $values */
function selfReferencing(array $values): void
{
    $walk = static function ($items, $prefix) use (&$walk): void {
        foreach ($items as $item) {
            $walk([], $prefix . $item);
        }
    };
    $walk($values, 'p');
    $walk = null;
}

final class Storage
{
    /** @var \SplObjectStorage<\stdClass, int>|null */
    private ?\SplObjectStorage $seen = null;

    /** @var \SplObjectStorage<\stdClass, string> */
    private static \SplObjectStorage $shared;

    public function fill(): void
    {
        $this->seen = new \SplObjectStorage();
        self::$shared = new \SplObjectStorage();
    }
}

function truthyOrEmpty(mixed $data): void
{
    $data = $data ?: '';
    $known = '' !== $data ? 1 : 2;
    $joined = $data;
}

/**
 * @template TKey of array-key
 * @param TKey|array<array-key, TKey> $keys
 */
function keyOrKeys(mixed $keys): void
{
    if (is_array($keys)) {
        $many = $keys;
    } else {
        $one = $keys;
    }
}

/** @param int|false|array{a?: int} $maybe */
function issetOffset($maybe, string $url): void
{
    if (isset($maybe['a'])) {
        $held = $maybe;
    }
    $parts = parse_url($url);
    if (isset($parts['path'])) {
        $path = $parts['path'];
    }
}

function callableArray(callable $callback): void
{
    if (is_array($callback)) {
        $target = $callback[0];
        $method = $callback[1];
    }
}

/** @param (callable('out'|'err', string): void)|null $callback */
function runWith(?callable $callback = null): void
{
}

function ternaryCallback(bool $quiet): void
{
    runWith($quiet ? null : function ($type, $line): void {
        $written = $line;
    });
}

/** @param array<mixed> $prefixes */
function trimmedEach(array $prefixes): void
{
    foreach ($prefixes as $locale => $prefix) {
        $prefixes[$locale] = trim(is_string($prefix) ? $prefix : '');
    }
    $trimmed = $prefixes;
}

function digits(mixed $value): void
{
    if (ctype_digit($value)) {
        $digits = $value;
    } else {
        $other = $value;
    }
}

function armed(mixed $value): void
{
    $picked = match (true) {
        $value instanceof \Stringable, is_null($value) => $value,
        default => null,
    };
}

/**
 * @param array{a: int, ...<string>}|array{b: int, ...<string>} $either
 * @param array{a?: int, b?: string} $optional
 */
function nonEmptyShapes(array $either, array $optional): void
{
    $joined = $either;
    if ($optional !== []) {
        $filled = $optional;
    }
    if (count($optional) > 0) {
        $counted = $optional;
    }
}

/** @param array{a: int, b: int} $declared */
function keyOrder(array $declared, int $i, bool $c): void
{
    $literal = ['a' => $i, 'b' => $i];
    if ($literal === ['b' => $i, 'a' => $i]) {
        $reordered = $literal;
    }
    $first = array_key_first($declared);
    $either = $c ? ['a' => $i, 'b' => $i] : ['b' => $i, 'a' => $i];
    $anyFirst = array_key_first($either);
    $known = array_key_first($literal);
}

/**
 * @param list<int> $list
 * @param non-empty-array<string, int> $map
 * @param array{a: int, b?: string, c: bool} $shape
 * @param 'a'|'c' $either
 */
function unsets(array $list, array $map, array $shape, string $either, string $name, int $at): void
{
    $pair = [1, 2];
    unset($pair[1]);
    $last = $pair;
    $triple = [1, 2, 3];
    unset($triple[1]);
    $gapped = $triple;
    unset($list[0]);
    $shifted = $list;
    unset($map['x']);
    $mapped = $map;
    $named = $shape;
    unset($named['a']);
    $chosen = $shape;
    unset($chosen[$either]);
    $any = $shape;
    unset($any[$name]);
    $positions = [1, 2, 3];
    unset($positions[$at]);
}

function unsetsUntyped(array $untyped): void
{
    unset($untyped[0]);
    $kept = $untyped;
}

/**
 * @param array{0: 1, 1?: 2, 2?: 3} $optional
 * @param array{0: 1, 5?: 2} $gapped
 * @param array{a: int} $named
 */
function appends(bool $first, bool $second, array $optional, array $gapped, array $named): void
{
    $maybe = [1];
    if ($first) {
        $maybe[] = 'x';
    }
    $appended = $maybe;
    $built = [];
    if ($first) {
        $built[] = 1;
    }
    if ($second) {
        $built[] = 2;
    }
    $collected = $built;
    $optional[] = 'x';
    $gapped[] = 'x';
    $named[] = 'x';
    $after = [$optional, $gapped, $named];
}

function castDigits(int|string $either, int $number, ?bool $flag): void
{
    if (ctype_digit((string) $either)) {
        $digitsOrNumeric = $either;
    } else {
        $negativeOrString = $either;
    }
    if (ctype_digit((string) $number)) {
        $unchanged = $number;
    } else {
        $negative = $number;
    }
    if (ctype_digit((string) $flag)) {
        $set = $flag;
    } else {
        $unset = $flag;
    }
}

function mixedWrites(mixed $explicit, $implicit): void
{
    $explicit[0] = 1;
    $written = $explicit;
    $explicit[] = 2;
    $implicit['a']['b'] = 3;
    $nested = $implicit;
}

function nestedMixedWrites(array $rows, int $line, int $column): void
{
    $rows[$line][$column] = new \stdClass();
    $cell = $rows[$line][$column];
}

function appendedToNull(bool $flag): void
{
    $nothing = null;
    $nothing[] = 1;
    $first = $nothing;
    $maybe = $flag ? [2] : null;
    $maybe[] = 3;
    $grown = $maybe;
}

interface Shaped
{
}

/**
 * @template TShape of Shaped
 * @template TFree
 * @template TCount = int
 */
final class Unbound
{
}

function unboundTemplates(): void
{
    $unbound = new Unbound();
    $storage = new \SplObjectStorage();
}

/**
 * @param int<0, max> $natural
 * @param int<-2, 2> $small
 * @param 'a'|'b' $letter
 * @param numeric-string $numeric
 * @param lowercase-string $lower
 * @param list<string> $parts
 */
function concatenations(int $any, int $natural, int $small, bool $flag, ?string $maybe, string $letter, string $numeric, string $lower, string $text, float $real, array $parts): void
{
    $digits = '1' . $natural;
    $signed = '1' . $any;
    $spaced = $numeric . '5';
    $suffixed = $natural . '5e3';
    $flagged = 'a' . $flag;
    $pairs = $letter . $letter;
    $optional = $letter . $maybe;
    $cased = $lower . 'x';
    $mixedCase = $lower . 'X';
    $zero = '0' . $text;
    $finite = $small . '';
    $floating = 'a' . $real;
    $grown = 'a';
    foreach ($parts as $part) {
        $grown .= 'b';
    }
    $zeros = '0';
    foreach ($parts as $part) {
        $zeros .= '0';
    }
    $widened = [$grown, $zeros];
}
