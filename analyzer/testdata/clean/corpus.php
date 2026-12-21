<?php

namespace Corpus;

use Closure;
use ReflectionClass;

/**
 * @template TKey
 * @template TValue
 */
interface Arrayable
{
}

/**
 * @template TKey of array-key
 * @template TValue
 */
class Collection
{
    /** @param Arrayable<TKey, TValue>|iterable<TKey, TValue>|null $items */
    public function __construct($items = [])
    {
    }

    /**
     * @param int $from
     * @param int $to
     * @param int $step
     * @return static<int, int>
     */
    public static function range($from, $to, $step = 1)
    {
        return new static(range($from, $to, $step));
    }

    /**
     * @param int $size
     * @return list<array<mixed>>
     */
    public function chunk($size, array $items): array
    {
        if ($size <= 0) {
            return [];
        }
        return array_chunk($items, $size);
    }
}

/**
 * @template TKey of array-key
 * @template TValue
 * @param Arrayable<TKey, TValue>|iterable<TKey, TValue>|null $value
 * @return Collection<TKey, TValue>
 */
function collect($value = []): Collection
{
    return new Collection($value);
}

class Lottery
{
    /** @param int<1, max>|null $outOf */
    public function __construct($outOf = null)
    {
    }

    /** @param int|null $outOf */
    public static function odds($outOf = null): static
    {
        return new static($outOf);
    }
}

/** @return list<string> */
function split(string $string, int $length): array
{
    if (1 > $length) {
        throw new \InvalidArgumentException();
    }
    return str_split($string, $length);
}

class Node
{
    /** @param array{flags?: int, extends?: string|null} $subNodes */
    public function __construct(array $subNodes = [])
    {
    }
}

/** @param array<mixed> $stack */
function legacyShape(array $stack): Node
{
    return new Node(['type' => $stack[1], 'extends' => $stack[2]]);
}

/** @param class-string|ReflectionClass<object> $reflection */
function scoped(ReflectionClass|string $reflection): void
{
}

function shared(string $abstract): bool
{
    if (! class_exists($abstract)) {
        return false;
    }
    scoped($abstract);
    return true;
}

function unknownCatch(): void
{
    try {
        scoped(\stdClass::class);
    } catch (\Missing\ParseException $e) { // @phpstan-ignore class.notFound
        throw new \InvalidArgumentException('unparsed', 0, $e);
    }
}

class DateFactory
{
    /** @var callable|null */
    protected static $callable;

    public function make(): mixed
    {
        if (static::$callable) {
            return call_user_func(static::$callable, 1);
        }
        return null;
    }
}

#[\Attribute]
class UseResource
{
    public function __construct(public string $class)
    {
    }
}

/** @param class-string $class */
function resource(string $class): ?string
{
    $attributes = (new ReflectionClass($class))->getAttributes(UseResource::class);
    return $attributes !== [] ? $attributes[0]->newInstance()->class : null;
}

class Use_
{
    const TYPE_UNKNOWN = 0;
    const TYPE_NORMAL = 1;
    const TYPE_FUNCTION = 2;
    const TYPE_CONSTANT = 3;
}

class UseItem
{
    /** @var Use_::TYPE_* */
    public int $type = 0;
}

class NameContext
{
    /** @param Use_::TYPE_* $type */
    public function addAlias(int $type): void
    {
    }

    /** @param Use_::TYPE_* $type */
    public function resolve(UseItem $use, int $type): void
    {
        $type |= $use->type;
        $this->addAlias($type);
    }
}

function mapped(string $packed): string|false
{
    return inet_ntop(~substr($packed, 12));
}

class UnicodeString
{
    private function searchFrom(string $haystack, string $needle, int $offset, ?int &$length = null): int|false
    {
        return false;
    }

    public function replace(string $string, string $from, string $to): string
    {
        $result = '';
        $offset = 0;
        while (isset($string[$offset]) && false !== $i = $this->searchFrom($string, $from, $offset, $length)) {
            $result .= substr($string, $offset, $i - $offset).$to;
            $offset = $i + $length;
        }
        return $result.substr($string, $offset);
    }
}

/** @param array<string, string> $params */
function buildUrl(array $params): string
{
    return http_build_query($params);
}

/** @param array<string, string> $params */
function signed(array $params): string
{
    $values = 0;
    array_walk_recursive($params, static function () use (&$values) {
        ++$values;
    });
    return buildUrl($params);
}

/**
 * @param list<string> $parts
 * @return list<string>
 */
function withoutLast(array $parts): array
{
    array_pop($parts);
    return $parts;
}

function replaceMatches(string $pattern, Closure $replace, string $value): ?string
{
    return preg_replace_callback($pattern, $replace, $value);
}

/** @param int $times */
function times($times): void
{
}

/** @param callable|int|null $callback */
function numeric($callback): void
{
    if (is_numeric($callback)) {
        times($callback);
    }
}

/** @param callable|string $callback */
function call($callback): mixed
{
    return null;
}

/** @param object{newInstance: Closure(): object} $concrete */
function selfBuilding(object $concrete): mixed
{
    return call([$concrete, 'newInstance']);
}

function keyOf(mixed $itemKey): mixed
{
    if (is_object($itemKey) && method_exists($itemKey, '__toString')) {
        $itemKey = (string) $itemKey;
    }
    return $itemKey;
}

abstract class AbstractString
{
    public function join(): static
    {
        return clone $this;
    }

    /** @return static */
    public function trimPrefix()
    {
        return clone $this;
    }
}

class ByteString extends AbstractString
{
    public function join(): static
    {
        $str = parent::join();
        return $str;
    }

    public function trimPrefix(): static
    {
        return parent::trimPrefix();
    }
}

class Container
{
    /** @var static|null */
    protected static $instance;

    /** @return static */
    public static function getInstance()
    {
        return static::$instance ??= new static();
    }
}

/** @return string[] */
function upperParts(string $value): array
{
    return explode(',', $value);
}

/** @return Collection<int, string> */
function upperCollection(string $value): Collection
{
    return new Collection(upperParts($value));
}

function prepared(\PDO $pdo): \PDOStatement
{
    $statement = $pdo->prepare('SELECT 1');
    $statement->execute();
    return $statement;
}

function anchored(mixed $pattern): string
{
    return '#^(?:' . preg_replace('/\(\?=\)/', '', $pattern) . ')$#';
}

class Route
{
    public function compile(): string
    {
        return '';
    }
}

class Routes
{
    public function get(string $name): ?Route
    {
        return null;
    }
}

function compiledRoute(Routes $routes, ?Route $route, string $name): string
{
    if (null === $route ??= $routes->get($name)) {
        throw new \InvalidArgumentException($name);
    }
    return $route->compile();
}

function timed(callable $callback): mixed
{
    $exception = null;
    try {
        $result = $callback();
    } catch (\Throwable $caught) {
        $exception = $caught;
    }
    if ($exception) {
        throw $exception;
    }
    return $result;
}

class HostMatcher
{
    public bool $matchHost = false;

    public function matched(string $host, string $path): string
    {
        if ($this->matchHost) {
            $lowered = strtolower($host);
        }
        return $this->matchHost ? $lowered . '.' . $path : $path;
    }
}

class Moment extends \DateTime
{
    public static function fromInterface(\DateTimeInterface $date): static
    {
        return static::createFromInterface($date);
    }
}

class RequestFailure extends \Exception
{
}

function callableResponse(\Throwable $e): bool
{
    return $e instanceof RequestFailure && is_callable([$e, 'hasResponse']) && $e->hasResponse();
}

class RecordedPairs
{
    /** @var list<array{0: RequestFailure, 1: \Exception|null}> */
    protected $recorded = [];

    /** @return Collection<int, array{0: RequestFailure, 1: \Exception|null}> */
    public function recorded()
    {
        return new Collection($this->recorded);
    }
}

/**
 * @template THandler
 */
class HandlerStack
{
    /** @return Collection<int, string> */
    public function __invoke(\Exception $request, array $options)
    {
        return new Collection([]);
    }
}

class HttpClient
{
    /**
     * @param array{handler?: callable(\Exception, array<array-key, mixed>): Collection<int, string>, cookies?: bool} $config
     */
    public function __construct(array $config = [])
    {
    }
}

/**
 * @param HandlerStack<callable> $stack
 */
function createClient($stack): HttpClient
{
    return new HttpClient(['handler' => $stack, 'cookies' => true]);
}

class CollectedResources
{
    /** @var array<class-string, class-string|false> */
    protected static $cachedCollects = [];

    /** @return class-string|null */
    protected function collects()
    {
        if (static::$cachedCollects[static::class]) {
            return static::$cachedCollects[static::class];
        }
        return null;
    }
}

class JsonApiInformation
{
    /** @var array{version?: string, ext?: array, profile?: array, meta?: array} */
    public static $information = [];

    public static function configure(?string $version = null, array $ext = [], array $profile = [], array $meta = []): void
    {
        static::$information = array_filter([
            'version' => $version,
            'ext' => $ext,
            'profile' => $profile,
            'meta' => $meta,
        ]);
    }
}

/**
 * @param list<int> $list
 * @param int<0, max> $index
 */
function poppedWithinCount(array $list, int $index): int
{
    if ($index < count($list)) {
        return array_pop($list);
    }
    return 0;
}

/**
 * @template T
 */
class TransformedBox
{
    /**
     * @template U
     * @param callable(T): U $callback
     * @return $this
     * @phpstan-this-out static<U>
     */
    public function transform(callable $callback): static
    {
        return $this;
    }

    /**
     * @return list<T>
     */
    public function all(): array
    {
        return [];
    }
}

final class TransformedName
{
    public string $name = '';
}

/**
 * @param TransformedBox<int> $box
 * @return list<string>
 */
function transformedNames(TransformedBox $box): array
{
    return array_map(
        fn (TransformedName $named): string => $named->name,
        $box->transform(fn (int $n): TransformedName => new TransformedName())->all(),
    );
}
