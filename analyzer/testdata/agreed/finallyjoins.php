<?php
namespace Agreed\Finallyjoins;
abstract class V {
  abstract function f(mixed $x): string;
  /** @param array<int|string, string> $args */
  function l1(array $args): void { $ps = null;
    foreach ($args as $k => $v) { if (null === $ps) { $c = $k; $ps = [$k]; } echo $c; } }
  /** @param array<int|string, string> $args */
  function l2(array $args): void { $ps = null;
    foreach ($args as $k => $v) { if ($v === 'a') { continue; } if (null === $ps) { $c = $k; $ps = [$k]; } echo $c; } }
  /** @param array<int|string, string> $args */
  function l3(array $args): void { $ps = null;
    foreach ($args as $k => $v) { if (null === $ps) { $c = $k; $ps = [$k]; } if ($v === 'a') { continue; } echo $c; } }
  /** @param array<int|string, string> $args */
  function l4(array $args): void { $ps = null;
    foreach ($args as $k => $v) { if (null === $ps) { $c = $k; $ps = [$k]; } foreach ($ps as $p) { echo $p; continue 2; } echo $c; } }
  /** @param array<int|string, string> $args */
  function l5(array $args): void { $ps = null;
    foreach ($args as $k => $v) { if (null === $ps) { $c = $k; $ps = [$k]; } foreach ($ps as $p) { if ($p === 5) { $c = 'a'; continue 2; } } echo $c; } }
  function t1(bool $u): void { if ($u) { try { $res = $this->f(1); $u = '' !== $res; } catch (\Throwable) { $u = false; } } if (!$u) { $res = $this->f(2); } echo $res; }
  function t2(bool $u): void { if ($u) { $res = $this->f(1); $u = '' !== $res; } if (!$u) { $res = $this->f(2); } echo $res; }
  function t3(bool $u): void { try { $res = $this->f(1); $u = '' !== $res; } catch (\Throwable) { $u = false; } if (!$u) { $res = $this->f(2); } echo $res; }
  function t4(bool $u): void { if ($u) { try { $res = $this->f(1); $u = true; } catch (\Throwable) { $u = false; } } if (!$u) { $res = $this->f(2); } echo $res; }
  /** @param array<string, string> $st */
  function k1(array $st, string $p): void { $defs = []; foreach ($st as $k => $v) { $defs[$id = $p . $k] = $v; } foreach ($defs as $k => $d) { echo $id; } }
  /** @param array<string, string> $st */
  function k2(array $st, string $p): void { $defs = []; foreach ($st as $k => $v) { $id = $p . $k; $defs[$id] = $v; } foreach ($defs as $k => $d) { echo $id; } }
  /** @param array<string, string> $st */
  function k3(array $st, string $p): void { $defs = []; foreach ($st as $k => $v) { $id = $p . $k; $defs[] = $v; } foreach ($defs as $k => $d) { echo $id; } if ($defs) { echo $id; } }
  /** @param array<string, string> $st */
  function k4(array $st, string $p): void { $defs = []; foreach ($st as $k => $v) { $id = $p . $k; $defs[] = $v; } if (count($defs) === 0) { return; } echo $id; }
  /** @param ?resource $l */
  function r(bool $q, $l): int { try { if ($q) { $l = null; return 5; } return 6; } finally { \Agreed\shown($l); } }
  /** @param resource $l */
  function r2(bool $q, $l): int { try { if ($q) { $l = null; return $this->r(true, $l); } return 6; } finally { \Agreed\shown($l); } }
  /** @param resource $l */
  function r3(bool $q, $l): int { while (true) { try { if ($q) { $l = null; return 5; } if (rand()) continue; } finally { \Agreed\shown($l); } } }
}
