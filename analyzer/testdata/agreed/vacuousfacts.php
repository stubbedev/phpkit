<?php
namespace Agreed\Vacuousfacts;
abstract class V {
  abstract function f(mixed $x): string;
  function k(bool $q): void { $x = 'a'; try { $x = 6; $this->f(1); $x = 7; } catch (\Throwable $e) { $x = 2; } finally { \Agreed\shown($x); }  }
  function k2(bool $q): void { $x = 'a'; try { $x = 6; $this->f(1); $x = 7; } catch (\Throwable) { $x = 2; } finally { \Agreed\shown($x); }  }
  function k3(bool $q): void { try { $x = 6; $this->f(1); $x = 7; } catch (\Throwable) { $x = 2; } finally { \Agreed\shown($x); }  }
}
