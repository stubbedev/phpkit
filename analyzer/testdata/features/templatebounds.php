<?php

namespace Templatebounds;

use function PHPStan\dumpType;

class Model
{
    /** @return Builder<static> */
    public static function query(): Builder { return new Builder(new static); }
}

/** @template TModel of Model */
class Builder
{
    /** @param TModel $model */
    public function __construct(public Model $model) {}
}

class Relations
{
    /**
     * @template TPivot of Model
     * @template TTable of string|null
     *
     * @param class-string<TPivot>|TTable $table
     */
    public function belongs($table = null): string
    {
        dumpType($table);
        $table ??= $this->joining();
        dumpType($table);

        return $table;
    }

    /**
     * @template TTable of string|null
     * @param TTable $table
     * @param TTable $other
     */
    public function plain($table, $other): void
    {
        if ($table !== null) {
            dumpType($table);
        } else {
            dumpType($table);
        }
        if (is_string($other)) {
            dumpType($other);
        }
        dumpType($other ?? 1);
    }

    public function joining(): string { return 'a'; }

    /**
     * @template TModel of Model
     *
     * @param class-string<TModel>|\Closure|null $class
     * @param (\Closure(Builder<TModel>): mixed)|null $callback
     * @return Builder<TModel>
     */
    protected function query(string $key, $class = null, ?\Closure $callback = null)
    {
        if ($class instanceof \Closure) {
            $callback = $class;
            $class = null;
        }
        dumpType($class);
        $class ??= $this->guess($key);
        dumpType($class);
        $query = $class::query();
        dumpType($query);
        if ($callback) {
            dumpType($callback);
        }

        return $query;
    }

    /** @return class-string<Model> */
    private function guess(string $key): string { return Model::class; }

    /**
     * @template TIntermediate of Model
     *
     * @param string|Many<TIntermediate, covariant $this>|One<TIntermediate, covariant $this> $relationship
     * @return (
     *     $relationship is string
     *     ? Pending<Model, $this>
     *     : (
     *          $relationship is Many<TIntermediate, $this>
     *          ? Pending<TIntermediate, $this, Many<TIntermediate, $this>>
     *          : Pending<TIntermediate, $this, One<TIntermediate, $this>>
     *     )
     * )
     */
    public function through($relationship)
    {
        if (is_string($relationship)) {
            $relationship = $this->{$relationship}();
        }
        dumpType($relationship);
        $made = new Pending($this, $relationship);
        dumpType($made);

        return $made;
    }
}

/**
 * @template TRelated of Model
 * @template TDeclaring of object
 */
class Relation {}

/**
 * @template TRelated of Model
 * @template TDeclaring of object
 * @extends Relation<TRelated, TDeclaring>
 */
class Many extends Relation {}

/**
 * @template TRelated of Model
 * @template TDeclaring of object
 * @extends Relation<TRelated, TDeclaring>
 */
class One extends Relation {}

/**
 * @template TIntermediate of Model
 * @template TDeclaring of object
 * @template TLocal of Many<TIntermediate, TDeclaring>|One<TIntermediate, TDeclaring> = Many<TIntermediate, TDeclaring>
 */
class Pending
{
    /**
     * @param TDeclaring $root
     * @param TLocal $local
     */
    public function __construct(public object $root, public $local) {}
}

/**
 * @template TValue
 */
class Values
{
    /** @var array<TValue> */
    private array $items = [];

    /**
     * @template TReduce
     * @template TInitial
     *
     * @param callable(TReduce|TInitial, TValue): TReduce $callback
     * @param TInitial $initial
     * @return TReduce|TInitial
     */
    public function reduce(callable $callback, $initial = null)
    {
        foreach ($this->items as $item) {
            $initial = $callback($initial, $item);
        }

        return $initial;
    }

    /** @return float|int|null */
    public function average(): mixed
    {
        $reduced = $this->reduce(static function (&$reduce, $value) {
            $reduce[0] += 1;
            $reduce[1]++;

            return $reduce;
        }, [0, 0]);
        dumpType($reduced);

        return $reduced[1] ? $reduced[0] / $reduced[1] : null;
    }
}
