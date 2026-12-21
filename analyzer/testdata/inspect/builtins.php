<?php

namespace Inspect;

/**
 * @param list<string> $list
 * @param array<string, int> $map
 * @param non-empty-array<string, int> $filled
 * @param \Iterator<string, int> $iterator
 */
function builtins(array $list, array $map, array $filled, \Iterator $iterator, string $text, $unknown): void
{
    $found = array_search('x', $list);
    $decoded = base64_decode($text);
    $strictly = base64_decode($text, true);
    $counted = count_chars($text, 3);
    $counts = count_chars($text);
    $pieces = preg_split('/,/', $text, -1, PREG_SPLIT_NO_EMPTY);
    $offsets = preg_split('/,/', 'a,b', -1, PREG_SPLIT_OFFSET_CAPTURE);
    $ord = mb_ord($text, 'UTF-8');
    $copied = iterator_to_array($iterator);
    $values = iterator_to_array($iterator, false);
    $first = array_key_first($map);
    $last = array_key_last($filled);
    $replaced = str_replace('a', 'b', $unknown);
}

/**
 * @param non-empty-string $name
 * @param non-empty-list<non-empty-string> $parts
 * @param list<string> $words
 */
function strings(string $name, array $parts, array $words, string $text): void
{
    $lower = strtolower($name);
    $upper = strtoupper('Hello');
    $first = ucfirst($name);
    $titled = ucwords('hello big world');
    $split = explode('\\', $name);
    $limited = explode(',', $text, -1);
    $joined = implode('\\', $parts);
    $glued = implode(',', $words);
}

/**
 * @template T of int
 * @param T $value
 * @return T
 */
function defaulted(int $value = 5): int
{
    return $value;
}

function matches(string $text): void
{
    preg_match('/x/', $text, $plain);
    preg_match('/x/', $text, $offsets, PREG_OFFSET_CAPTURE);
    $five = defaulted();
}

/**
 * @param list<string> $list
 * @param array<string, int> $map
 * @param non-empty-list<string> $filled
 * @param list<array{id: int, name: string}> $rows
 */
function arrays(array $list, array $map, array $filled, array $rows, string $path): void
{
    $sliced = array_slice($list, 1);
    $kept = array_slice($list, 1, null, true);
    $reversed = array_reverse($filled);
    $unique = array_unique($filled);
    $combined = array_combine($list, $list);
    $filledFrom = array_fill(0, 3, 'x');
    $keyed = array_fill_keys($list, 0);
    $chunks = array_chunk($list, 2);
    $names = array_column($rows, 'name');
    $byId = array_column($rows, 'name', 'id');
    $replaced = array_replace($map, ['a' => 1]);
    $popped = array_pop($list);
    $shifted = array_shift($filled);
    $random = array_rand($map);
    $lowered = array_change_key_case($map);
    $counted = array_count_values($list);
    $sum = array_sum($map);
    $diff = array_diff_key($map, $map);
    $found = array_find($map, fn (int $value): bool => $value > 1);
    $first = reset($filled);
    $next = next($filled);
    $key = key($map);
    $firstKey = array_key_first($filled);
    $values = array_values($filled);
    $env = getenv('HOME');
    $everything = getenv();
    $extension = pathinfo($path, PATHINFO_EXTENSION);
    $info = pathinfo($path);
    $url = parse_url($path);
    $host = parse_url($path, PHP_URL_HOST);
    $port = parse_url($path, PHP_URL_PORT);
    $chars = str_split($path);
    $now = microtime(true);
    $order = version_compare('1.0', '2.0');
    $older = version_compare('1.0', '2.0', '<');
    $dice = random_int(1, 6);
    $largest = max($filled);
    $pieces = explode($path, 'a,b');
    $doubled = array_map(fn ($value) => $value * 2, $map);
    $same = transform($path, fn ($text) => $text);
}

/**
 * @template TValue
 * @template TReturn
 * @param TValue $value
 * @param callable(TValue): TReturn $callback
 * @return TReturn
 */
function transform($value, callable $callback)
{
    return $callback($value);
}

function references(): void
{
    $count = 0;
    $items = [];
    $collect = function (string $item) use (&$count, &$items): void {
        $count++;
        $items[] = $item;
    };
    $collect('a');
    $after = $count;
    $listed = $items;
}

/** @param non-empty-array<int, string> $names */
function mappedNonEmpty(array $names): void
{
    $mapped = array_map(fn (string $name): mixed => $name, $names);
}

function callableMethod(callable $callback): string
{
    $class = is_string($callback[0]) ? $callback[0] : $callback[0]::class;
    return "{$class}@{$callback[1]}";
}

function scanned(string $value, string $format): void
{
    $any = sscanf($value, $format);
    $counted = sscanf($value, $format, $first);
    $parts = sscanf($value, '%d-%2s');
}

interface Labeled extends \BackedEnum
{
}

function backingValues(\BackedEnum $backed, Labeled $labeled): void
{
    $value = $backed->value;
    $label = $labeled->value;
}

function filtered(string $value, int $number, array $values, int $filter): void
{
    $boolean = filter_var($value, FILTER_VALIDATE_BOOLEAN);
    $nullable = filter_var($value, FILTER_VALIDATE_BOOLEAN, FILTER_NULL_ON_FAILURE);
    $integer = filter_var($value, FILTER_VALIDATE_INT);
    $kept = filter_var($number, FILTER_VALIDATE_INT);
    $literal = filter_var('12', FILTER_VALIDATE_INT);
    $address = filter_var($value, FILTER_VALIDATE_IP, FILTER_FLAG_IPV6);
    $raw = filter_var($value);
    $array = filter_var($values, FILTER_VALIDATE_INT);
    $dynamic = filter_var($value, $filter);
}

function subclassed(string $class, object $object, string $other): void
{
    if (is_subclass_of($class, \BackedEnum::class)) {
        $enumClass = $class;
    }
    if (is_subclass_of($object, \BackedEnum::class)) {
        $enum = $object;
    }
    if (is_a($other, \BackedEnum::class, true)) {
        $named = $other;
    }
    if (is_a($object, \Countable::class)) {
        $countable = $object;
    }
}

/** @param 'a_b'|'c_d'|'e_f'|'g_h' $name */
function replacedNames(string $name): void
{
    $replaced = str_replace('_', '-', $name);
}

/** @param class-string $name */
function relations(object $object, string $name, string $text): void
{
    $ofObject = class_implements($object);
    $ofName = class_implements($name);
    $loaded = class_parents($name, false);
    $ofText = class_uses($text);
}

/** @param list<non-empty-string> $lines */
function converted(array $lines, string $text): void
{
    $convertedLines = mb_convert_encoding($lines, 'UTF-8', 'utf8');
    $convertedText = mb_convert_encoding($text, 'UTF-8');
    $detected = mb_convert_encoding($text, 'UTF-8', 'auto');
    $listed = mb_convert_encoding($text, 'UTF-8', 'ASCII,UTF-8');
}

/** @param non-empty-string $word */
function formatted(string $text, string $word, int $number, false|string $maybe, string $format): void
{
    $prefixed = sprintf('-%s', $maybe);
    $plain = sprintf('%s', $text);
    $numeric = sprintf('%d', $number);
    $padded = sprintf('%05d', $number);
    $zero = sprintf('%d%s', $number, $text);
    $literal = sprintf('%s', 'abc');
    $joined = sprintf('%s%s', $word, $number);
    $empty = sprintf('%s%s', $text, $text);
    $dynamic = sprintf($format, $text);
    $listed = vsprintf('[%s] %s', [$text, $word]);
    $lower = sprintf('id-%d', $number);
}

function formattedConstants(): void
{
    $path = sprintf('%swp-content', '/');
    $code = sprintf('%05d|%-4s|%x|%+.2f|%e', -42, 'ab', 255, 3, 1200);
}

final class Shortcut
{
    public function shortcut(): ?string
    {
        return null;
    }
}

function contained(Shortcut $option, ?string $text): void
{
    if (strpos($text ?? '', '|') !== false) {
        $direct = $text;
    }
    $pos = strpos($option->shortcut() ?? '', '|');
    if (false !== $pos) {
        $remembered = $option->shortcut();
    }
    if (str_contains((string) $text, '0')) {
        $cast = $text;
    }
}

function splitLimits(string $subject, ?int $nullable, int $limit): void
{
    $unlimited = preg_split('/,/', $subject, $nullable);
    $limited = preg_split('/,/', $subject, $limit);
}

function writtenReferences(\PDOStatement $statement, string $id, string $file): void
{
    $statement->bindParam(':id', $id);
    $bound = $id;
    getimagesize($file, $info);
    $imageInfo = $info;
}

/** @param list<string> $names */
function sortedByLength(array $names): void
{
    usort($names, function ($left, $right): int {
        $compared = strlen($left) <=> strlen($right);
        return $compared;
    });
}

/** @param array<int, string> $names */
function callbackParameters(array $names): void
{
    $kept = array_filter($names, fn ($name) => $name !== '');
    $byKey = array_filter($names, fn ($position) => $position > 0, ARRAY_FILTER_USE_KEY);
    $byBoth = array_filter($names, fn ($name, $position) => $position > strlen($name), ARRAY_FILTER_USE_BOTH);
    $found = array_find($names, fn ($name, $position) => $position > strlen($name));
    array_walk($names, function ($name, $position, $prefix): void {
        $labelled = $prefix . $position . $name;
    }, '#');
}

function titled(string $text): ?string
{
    return preg_replace_callback('/\b./u', static fn (array $match): string => ucfirst($match[0]), $text);
}

/** @return array<mixed> */
function matchedByName(string $text, bool $all): array
{
    $match = $all ? 'preg_match_all' : 'preg_match';
    $found = $match('/\w+/', $text, $matches);
    return $matches;
}

function statSizes(\SplFileObject $file, string $path): int
{
    $stat = stat($path);
    return $file->fstat()['size'] + ($stat === false ? 0 : $stat['mtime']);
}

/** @param list<string> $headers */
function reducedWidths(array $headers): void
{
    $widest = array_reduce($headers, static fn ($max, $header) => max($max, strlen($header)), 0);
    $labels = array_reduce($headers, static function ($carry, $header) {
        $seen = $carry;
        return 'x';
    }, 'a');
    $lines = array_reduce($headers, static fn ($carry, $header) => $carry . $header);
}

/** @param list<string> $headers */
function mergedHeaders(array $headers, string $header, mixed $extra): void
{
    $split = array_merge($headers, preg_split('/\s*,\s*/', $header));
    $loose = array_merge($headers, $extra);
    $kept = array_merge($headers, $headers);
}

/**
 * @param array{a: int, b: string} $sealed
 * @param array{a?: int, b?: string} $optional
 * @param array{a: int, ...<string>} $unsealed
 * @param list{int, 1?: string} $listed
 */
function positions(array $sealed, array $optional, array $unsealed, array $listed, bool $flag): void
{
    $values = array_values($sealed);
    $keys = array_keys($sealed);
    $maybe = array_values($optional);
    $rest = array_values($unsealed);
    $restKeys = array_keys($unsealed);
    $literal = array_values(['x' => 1, 'y' => 'two']);
    $literalKeys = array_keys(['x' => 1, 5 => 'two']);
    $windowed = array_values($flag ? ['x' => 1, 'z' => 3] : ['x' => 1, 'y' => 'two', 'z' => 3]);
    $listKeys = array_keys($listed);
    $listValues = array_values($listed);
}

/**
 * @param non-empty-list<int> $filled
 * @param list<int> $list
 * @param array{a?: int, b?: string} $optional
 * @param array{a: int, ...<string>} $unsealed
 * @param list<list<int>> $nested
 */
function sizes(array $filled, array $list, array $optional, array $unsealed, array $nested, \Countable $countable, bool $flag, int $mode): void
{
    $literal = count([1, 2]);
    $nonEmpty = count($filled);
    $any = count($list);
    $ranged = count($optional);
    $atLeast = count($unsealed);
    $either = count($flag ? [1] : [1, 2, 3]);
    $recursive = count($nested, COUNT_RECURSIVE);
    $flat = count($filled, COUNT_RECURSIVE);
    $unknownMode = count($filled, $mode);
    $object = count($countable);
    $alias = sizeof($optional);
}

/**
 * @param array<string, int> $map
 * @param non-empty-array<string, int> $full
 * @param array{a: 1, b?: 2} $shape
 * @param array<string, list<int>> $lists
 */
function reindexes(array $map, array $full, array $shape, array $lists, string $key): void
{
    rsort($map);
    $descending = $map;
    shuffle($full);
    $shuffled = $full;
    usort($shape, fn (int $left, int $right): int => $left <=> $right);
    $ordered = $shape;
    $literal = [3, 1, 2];
    sort($literal);
    $sorted = $literal;
    $lists[$key] = [3, 1];
    sort($lists[$key]);
    $nested = $lists[$key];
}

/** @method string getCode() */
final class TextCoded extends \Exception
{
}

function errorCodes(\Exception $exception, \Throwable $throwable, \LogicException $logic, \PDOException $pdo, TextCoded $text, \UnexpectedValueException|\Error $either): void
{
    $loose = $exception->getCode();
    $anyThrowable = $throwable->getCode();
    $integer = $logic->getCode();
    $database = $pdo->getCode();
    $tagged = $text->getCode();
    $joined = $either->getCode();
}

function cached(\Memcached $memcached): void
{
    $value = $memcached->get('key');
}

/** @param list<float|int> $numbers */
function reducedNumbers(array $numbers): void
{
    $sum = array_reduce($numbers, fn ($carry, $number) => $carry + $number, 0);
    $typed = array_reduce($numbers, fn (float|int $carry, float|int $number): float|int => $carry + $number, 0);
}

/**
 * @param array{1, 5}|array{7} $either
 * @param array{a?: 3, b: 2} $optional
 */
function extremes(array $either, array $optional): void
{
    $larger = max(1, 2);
    $smaller = min(1, 2);
    $tiedMax = max(1, 1.0);
    $tiedMin = min(1, 1.0);
    $mixed = max(1.5, 1);
    $several = max(1, 3, 2);
    $tiedSeveral = min(1, 1.0, 2);
    $fromList = max([1, 5]);
    $fromFloats = min([3, 1.5, 2]);
    $fromEither = min($either);
    $fromOptional = max($optional);
    $withNan = max(NAN, 1);
}
