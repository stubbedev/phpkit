<?php

namespace Illuminate\Database\Concerns;

/** @template TValue */
trait BuildsQueries
{
    /**
     * @param int $count
     * @param callable(\Illuminate\Support\Collection<int, TValue>, int): mixed $callback
     * @return bool
     */
    public function chunk($count, callable $callback)
    {
        $results = $this->get();
        if ($results->count() === 0) {
            return true;
        }

        return $callback($results, 1) !== false;
    }

    /**
     * @param callable(TValue): mixed $callback
     * @return bool
     */
    public function each(callable $callback)
    {
        return $this->chunk(100, static function ($results) use ($callback) {
            foreach ($results as $value) {
                $callback($value);
            }
        });
    }
}
