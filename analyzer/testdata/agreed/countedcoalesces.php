<?php
namespace Agreed\Countedcoalesces;
/** @param array<string, list<int>>|null $q */
function a(?array $u, ?array $q, array $x): void {
 if (1 === count($u ?? [])) { \Agreed\shown($u); } else { \Agreed\shown($u); }
 if (count($u ?? [])) { \Agreed\shown($u); } else { \Agreed\shown($u); }
 if (count($u ?? []) > 0) { \Agreed\shown($u); } else { \Agreed\shown($u); }
 if (count($u ?? []) === 0) { \Agreed\shown($u); } else { \Agreed\shown($u); }
 if (count($u ?? [1]) > 0) { \Agreed\shown($u); }
}
