<?php

use JetBrains\PhpStorm\Deprecated;
use JetBrains\PhpStorm\Internal\LanguageLevelTypeAware;
use JetBrains\PhpStorm\Internal\PhpStormStubsElementAvailable;
use JetBrains\PhpStorm\Internal\TentativeType;

/**
 * @template TKey
 * @template TValue
 */
interface IteratorAggregate
{
    /**
     * @return Traversable<TKey, TValue>|TValue[]
     */
    #[TentativeType]
    public function getIterator(): Traversable;
}

class Kept
{
    /**
     * @param string $table
     * @param int|null $count
     * @param mixed ...$rest
     * @return array|false the rows
     * @throws Failure
     */
    #[Deprecated('use other()', since: '8.5')]
    public function signed($table, &$rows, $count, $flags = "\t", ...$rest) {}

    /**
     * @param string $value
     * @return static|null
     */
    #[TentativeType]
    public function tentative($value): ?static {}

    #[LanguageLevelTypeAware(['8.0' => 'bool'], default: '')]
    final public static function typed(#[LanguageLevelTypeAware(['8.0' => 'int'], default: '')] $at = 0) {}

    /** @param int $offset */
    public function stubbed($offset) {}

    public function existing() {}

    private function hidden() {}

    /**
     * @since 8.3
     * {@inheritDoc}
     */
    public function later() {}

    /** @removed 8.0 */
    public function earlier() {}

    public function PS_UNRESERVE_PREFIX_isset() {}
}

class Nodes extends Kept implements IteratorAggregate {}

class Breaks implements IteratorAggregate {}

class PDOStatement implements IteratorAggregate {}
