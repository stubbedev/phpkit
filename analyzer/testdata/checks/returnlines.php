<?php

declare(strict_types=1);

namespace Checks\ReturnLines;

interface Repository
{
    public function find(
        int $id,
    ): ?MissingRow;

    /**
     * @return MissingDoc
     */
    public function documented(
        int $id,
    ): object;

    /**
     * @return MissingUntyped
     */
    public function untyped(
        int $id,
    );
}

/** @param int $first */
function spread(
    int $first,
): MissingLeft|
    MissingRight {
    throw new \LogicException((string) $first);
}
