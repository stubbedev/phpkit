<?php
namespace Agreed\Itemsalone;
use function Agreed\shown;
class User {}
/** @template K of array-key
 * @template-covariant V
 * @implements \IteratorAggregate<K, V> */
class Listing implements \IteratorAggregate {
    /** @return \Iterator<K, V> */
    public function getIterator(): \Iterator { throw new \Exception(); }
}
/** @param Listing<int, User> $users
 * @return Listing<User> */
function users(Listing $users): Listing { return $users; }
/** @param Listing<int, int> $numbers
 * @return Listing<User> */
function numbers(Listing $numbers): Listing { return $numbers; }
/** @param Listing<User> $users */
function iterated(Listing $users): void { foreach ($users as $user) { shown($user); } }
