<?php

declare(strict_types=1);

namespace App;

interface Runs
{
    public function run(): int;
}

interface Stops extends Runs
{
    public function stop(): void;
}

trait Counts
{
    use Notes;

    public function count(): int
    {
        return $this->note() + 1;
    }
}

trait Notes
{
    public function note(): int
    {
        return 1;
    }
}

abstract class Task implements Runs
{
    use Counts;

    public function __construct(protected int $from = 0)
    {
    }

    public function run(): int
    {
        return $this->count() + static::unit() + self::unit();
    }

    public static function unit(): int
    {
        return 1;
    }
}

final class Job extends Task implements Stops, \Countable
{
    public function run(): int
    {
        $twice = fn (): int => parent::run() + parent::run();

        return $twice();
    }

    public function stop(): void
    {
        (new self(2))->run();
        half(strlen('stop'));
    }

    public static function unit(): int
    {
        return parent::unit() * 2;
    }
}
