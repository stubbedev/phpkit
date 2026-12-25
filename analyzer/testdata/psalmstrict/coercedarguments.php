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
}
