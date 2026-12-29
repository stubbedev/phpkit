<?php
namespace MappedByTemplate;
final class Same {
    /** @template U
     * @param U $u
     * @return U */
    public function __invoke(mixed $u): mixed { return $u; }
    /** @template U
     * @param U $u
     * @return U */
    public static function same(mixed $u): mixed { return $u; }
}
/** @template U
 * @param U $u
 * @return U */
function same(mixed $u): mixed { return $u; }
/** @template U
 * @param U $u
 * @return array{U, U} */
function twice(mixed $u): array { return [$u, $u]; }
/** @return list<int> */
function object(Same $same): array { return array_map($same, [1]); }
/** @return list<int> */
function pair(Same $same): array { return array_map([$same, '__invoke'], [1]); }
/** @return list<int> */
function name(): array { return array_map('MappedByTemplate\same', [1]); }
/** @return list<int> */
function method(): array { return array_map('MappedByTemplate\Same::same', [1]); }
/** @return list<int> */
function firstClass(Same $same): array { return array_map($same(...), [1]); }
/** @param list<int> $all
 * @return list<string> */
function wrong(array $all): array { return array_map('MappedByTemplate\twice', $all); }
/** @param array<string, int> $all
 * @return array<string, int> */
function keyed(array $all): array { return array_map(new Same(), $all); }
/** @param list<string> $all
 * @return list<string> */
function lower(array $all): array { return array_map('strtolower', $all); }
/** @param list<int> $all */
function total(array $all): int { return count(array_map('abs', $all)); }
echo json_encode([object(new Same()), pair(new Same()), name(), method(), wrong([1]), keyed(['a' => 1])]);
