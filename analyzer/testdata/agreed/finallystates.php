<?php
namespace Agreed\Finallystates;
class E1 extends \Exception {}
abstract class V {
  abstract function f(mixed $x): string;
  function a(): void { try { $r = 1; } finally { echo $r; } }
  function b(): void { try { $r = $this->f(1); $q = 5; } finally { echo $q; } }
  function c(): void { $x = 'a'; try { $x = null; $y = $this->f(1); $x = $y; } finally { \Agreed\shown($x); } }
  function d(bool $q): void { $x = 'a'; try { try { $x = 5; if ($q) { $x = 6; return; } $x = 7; } finally {  } $x = 8; } finally {  } }
  function e(bool $q): void { $x = 'a'; try { try { $x = 5; if ($q) { $x = 6; throw new E1; } $x = 7; } catch (E1 $e) { $x = 9; } } finally {  } }
  function g(bool $q): void { $x = 'a'; try { foreach ([1, 2, rand()] as $v) { $x = 5; if ($q) { $x = 6; break; } $x = 7; } $x = 8; } finally {  } }
  function h(bool $q): void { $x = 'a'; try { $x = 6; if ($q) { $x = 5; exit; } $x = 7; } finally { \Agreed\shown($x); } }
  function i(bool $q): void { $x = 'a'; try { $x = 6; $f = function () { $this->f(1); return 5; }; $x = 7; } finally { \Agreed\shown($x); } }
  function j(bool $q): void { $x = 'a'; try { $x = 6; $this->f(1); $x = 7; } catch (E1 $e) { $x = 1; $this->f(1); $x = 2; } finally { \Agreed\shown($x); } }
  function k(bool $q): void { $x = 'a'; try { $x = 6; $this->f(1); $x = 7; } catch (\Throwable $e) { $x = 2; } finally { \Agreed\shown($x); } \Agreed\shown($x); }
  function l(bool $q): int { $x = null; try { $x = $this->f(1); return 5; } finally { if ($x !== null) { echo $x; } } }
}
