<?php
namespace Callablepairs;
class U {
  /** @var array */ public $doc = [];
  public $im;
  /** @return array */
  function r() { return [1]; }
  function rn(): array { return [1]; }
  /** @param callable $cb */
  static function nm($cb) {
    $class = is_string($cb[0]) ? $cb[0] : $cb[0]::class;
    return "{$class}@{$cb[1]}";
  }
  /** @param mixed $files
   * @return mixed */
  public function a($files, mixed $m, $im, array $arr) {
    if (is_array($this->im) && !empty($this->im)) { strlen(array_shift($this->im)); }
    if (is_array($im) && !empty($im)) { strlen($im[0]); }
    if (is_array($im) && $im) { strlen($im[0]); }
    if (is_array($im) && count($im)) { strlen($im[0]); }
    [$x, $y] = $this->r(); strlen($x);
    [$x, $y] = $this->rn(); strlen($x);
    $q = $this->r(); strlen($q[0]);
    array_replace_recursive($arr, $m);
    $arr = array_replace_recursive($arr, $m);
    $arr = array_replace($arr, $m, $arr);
    array_merge($m);
    if (!$files) { return; }
    foreach ($files as $key => $file) {
      if (is_array($file)) { $files[$key] = $this->a($files[$key], 1, 2, []); }
      if (empty($files[$key])) { unset($files[$key]); }
      echo $files[$key];
    }
    foreach ($m as $k => $f) { echo $m[$k]; }
    if (isset($m['a'])) { echo $m['a']; }
    $m['b'] = 1; echo $m['b'];
    return 1;
  }
}
