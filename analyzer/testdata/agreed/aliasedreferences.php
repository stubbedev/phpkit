<?php
namespace Agreed\Aliasedreferences;
/**
 * @phpstan-type Info array{int, string}
 * @phpstan-type FieldMap array<string, array<int, Info>>
 */
class Fields {
    /** @phpstan-param FieldMap $defs */
    private function collect(string $k, array &$defs): void {
        if ($k !== '') { $this->collect('', $defs); }
        \Agreed\shown($defs);
        $defs[$k] ??= [];
        $defs[$k][] = [1, 'x'];
        \Agreed\shown($defs);
        $defs[$k][] = ['x', 1];
    }
    /** @return array<string, array<int, int>> */
    public function all(): array {
        $defs = [];
        $this->collect('a', $defs);
        \Agreed\shown($defs);
        return $defs;
    }
}
