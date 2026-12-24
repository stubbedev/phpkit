<?php

namespace App\MixedReturns;

interface Queue
{
    /** @return mixed */
    public function push(string $job);
}

abstract class Fake implements Queue
{
    /** @var list<string> */
    protected array $jobs = [];

    /**
     * Push a job.
     *
     * @param string $job
     * @return mixed
     */
    public function push(string $job)
    {
        $this->jobs[] = $job;
    }

    /** @return mixed */
    public function nothing() {}

    /** @return mixed */
    public function first()
    {
        if ($this->jobs !== []) {
            return $this->jobs[0];
        }
    }

    /** @return mixed */
    public function ends()
    {
        if ($this->jobs !== []) {
            return;
        }
    }

    /** @return mixed */
    public function throws()
    {
        throw new \LogicException('no');
    }

    /** @return mixed */
    public function yields()
    {
        yield $this->jobs;
    }

    /** @return mixed */
    public function closes()
    {
        $this->jobs = array_filter($this->jobs, function (string $job): bool { return $job !== ''; });
    }

    /** @return mixed */
    abstract public function declared();

    /** @return string */
    public function text()
    {
        $this->jobs = [];
    }

    /** @return string|null */
    public function maybeText()
    {
        $this->jobs = [];
    }

    /** @return void */
    public function silent()
    {
        $this->jobs = [];
    }

    public function native(): mixed
    {
        $this->jobs = [];
    }

    /**
     * @param string $name
     * @param string $value
     * @return mixed
     */
    public function __set($name, $value)
    {
        $this->jobs[] = $value;
    }

    public function undocumented()
    {
        $this->jobs = [];
    }
}

final class Kept extends Fake
{
    public function push(string $job)
    {
        $this->jobs[] = $job;
    }

    public function declared() { return 1; }
}

/** @return mixed */
function loose(array $jobs)
{
    echo count($jobs);
}

/** @return mixed */
function looseEmpty() {}
