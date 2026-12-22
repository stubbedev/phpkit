<?php
namespace Calledproperties;
class P {
  /** @var callable(\Throwable, static): bool */
  protected $cb;
  /** @var callable(\Throwable, self): bool */
  protected $cs;
  public function a(\Throwable $t): void { ($this->cb)($t, $this); call_user_func($this->cb, $t, $this); }
  public function b(\Throwable $t): void { ($this->cs)($t, $this); $x = $this; ($this->cs)($t, $x); ($this->cb)($t, new static); ($this->cb)($t, new self);}
}
/** @template TA of bool = false */
class G {
  /** @var callable(\Throwable, static): bool */
  protected $cb;
  /** @var static */
  protected $st;
  public function a(\Throwable $t): void { ($this->cb)($t, $this); $this->st = $this; $this->m($this); }
  /** @param static $x */
  public function m($x): void {}
}
/** @template TA of bool */
class H {
  /** @var callable(\Throwable, static): bool */
  protected $cb;
  /** @var callable(\Throwable, H<TA>): bool */
  protected $cc;
  /** @var static */
  protected $st;
  public function a(\Throwable $t): void { ($this->cb)($t, $this); $this->st = $this; $this->m($this); ($this->cc)($t, $this); }
  /** @param static $x */
  public function m($x): void {}
}
