<?php

declare(strict_types=1);

/**
 * @template-covariant TItem
 * @template-covariant TReason
 */
interface Promised
{
}

/**
 * @template TKey of array-key
 * @template-covariant TItem
 */
interface Listed
{
}

final class CoercedArguments
{
    /**
     * @param Promised<mixed, mixed> $promise
     * @return Promised<self, mixed>
     */
    public function item(Promised $promise): Promised
    {
        return $promise;
    }

    /**
     * @param Promised<self, mixed> $promise
     * @return Promised<self, mixed>
     */
    public function stated(Promised $promise): Promised
    {
        return $promise;
    }

    /**
     * @param Listed<array-key, self> $list
     * @return Listed<string, self>
     */
    public function keyed(Listed $list): Listed
    {
        return $list;
    }

    /**
     * @param Promised<mixed, mixed> $promise
     * @return Promised<self, mixed>
     */
    public function passed(Promised $promise): Promised
    {
        return $this->stated($promise);
    }

    /**
     * @param Promised<mixed, mixed> $promise
     * @return Closure(): Promised<self, mixed>
     */
    public function enclosed(Promised $promise): Closure
    {
        return
            /** @return Promised<self, mixed> */
            static function () use ($promise): Promised {
                return $promise;
            };
    }

    /**
     * @param Promised<mixed, mixed> $promise
     * @return callable(): Promised<stdClass, mixed>
     */
    public function sent(Promised $promise): callable
    {
        return static function () use ($promise): Promised {
            return $promise;
        };
    }

    /**
     * @param Promised<self, mixed> $promise
     * @return callable(): Promised<self, mixed>
     */
    public function sentStated(Promised $promise): callable
    {
        return static function () use ($promise): Promised {
            return $promise;
        };
    }

    /**
     * @param Promised<mixed, mixed> $promise
     * @return callable(int): (callable(): Promised<stdClass, mixed>)
     */
    public function sentArrow(Promised $promise): callable
    {
        return static fn (int $count): callable => static fn (): Promised => $promise;
    }

    /**
     * @template TResult
     * @param callable(): Promised<TResult, mixed> $callback
     * @return Promised<TResult, mixed>
     */
    private function called(callable $callback): Promised
    {
        return $callback();
    }

    /**
     * @param Promised<mixed, mixed> $promise
     * @return Closure(): Promised<self, mixed>
     */
    public function documented(Promised $promise): Closure
    {
        return function () use ($promise): Promised {
            return $this->called(
                /** @return Promised<self, mixed> */
                static function () use ($promise): Promised {
                    return $promise;
                }
            );
        };
    }
}

/** @param string|array<array-key, mixed> $path */
function written(mixed $target, $path): mixed
{
    return [$target, $path];
}

/** @param array-key $path */
function writtenAnyKey(mixed $target, $path): mixed
{
    return [$target, $path];
}

/**
 * @template TKey of array-key
 * @template TText of string
 */
final class WrittenPaths
{
    /**
     * @param TKey $key
     * @param TText $text
     */
    public function write(mixed $target, $key, $text): void
    {
        written($target, $key);
        written($target, $text);
        writtenAnyKey($target, $key);
    }
}

class AskedQuestion
{
    /** @param (callable(mixed): mixed)|null $validator */
    public function check(?callable $validator): void
    {
        var_dump($validator);
    }
}

final class ConfirmedQuestion extends AskedQuestion
{
}

final class ChosenQuestion
{
    /** @param (Closure(string): string)|int $validator */
    public function check(Closure|int $validator): void
    {
        var_dump($validator);
    }
}

function askedOfEither(AskedQuestion|ConfirmedQuestion $question, Closure $validator): void
{
    $question->check($validator);
    $question->check(null);
    $question->check(static fn (mixed $value): mixed => $value);
}

function askedOfOthers(AskedQuestion|ChosenQuestion $question, Closure $validator): void
{
    $question->check($validator);
    $question->check(null);
}

/** @template TItem */
final class RejectedItems
{
    /** @param (callable(TItem): bool)|bool|TItem $callback */
    public function reject(mixed $callback): void
    {
        var_dump($callback);
    }
}

/**
 * @param RejectedItems<mixed> $untold
 * @param RejectedItems<string> $told
 */
function rejectedItems(RejectedItems $untold, RejectedItems $told): void
{
    $untold->reject(static fn (string $item): bool => $item === '');
    $untold->reject(static fn (mixed $item): bool => $item === '');
    $untold->reject('');
    $told->reject(static fn (string $item): bool => $item === '');
}
