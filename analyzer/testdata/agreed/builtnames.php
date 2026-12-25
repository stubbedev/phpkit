<?php
namespace Agreed\Builtnames;
class Mail {}
class Text {}
final class Headers {
    private const MAP = ['date' => Mail::class, 'to' => [Text::class], 'x' => \ArrayObject::class];
    public function addMail(string $n, object $o): void {}
    public function addText(string $n, object $o): void {}
    public function addHeader(string $name, object $arg, array $more): void {
        $cls = self::MAP[strtolower($name)] ?? \Exception::class;
        \Agreed\shown($cls);
        if (is_array($cls)) { $cls = $cls[0]; }
        \Agreed\shown($cls);
        $parts = explode('\\', $cls);
        \Agreed\shown($parts);
        $last = array_pop($parts);
        \Agreed\shown($last);
        $m = 'add' . ucfirst($last);
        \Agreed\shown($m);
        if ('addException' === $m) { $m = 'addText'; }
        elseif ('addArrayObject' === $m) { $m = 'addMail'; }
        \Agreed\shown($m);
        $this->$m($name, $arg, $more);
    }
}
