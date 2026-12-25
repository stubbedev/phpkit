<?php

use Illuminate\Translation\ArrayLoader;
use Illuminate\Translation\Translator;

$untyped = new class implements Countable {
    #[ReturnTypeWillChange]
    public function count()
    {
        return '2';
    }
};
$translator = new Translator(new ArrayLoader(), 'en');
$held = true;
foreach ([$untyped, new ArrayObject([1, 2]), [1, 2]] as $two) {
    $held = $held && is_countable($two) && count($two) === 2 && $translator->choice('{1} one|[2,*] many', $two) === 'many';
}

return $held;
