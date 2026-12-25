<?php

use Doctrine\Inflector\Rules\Italian\Inflectible;
use Doctrine\Inflector\Rules\Italian\Rules;
use Doctrine\Inflector\Rules\Italian\Uninflected;

$held = Rules::getSingularRuleset() != Rules::getPluralRuleset();
foreach ([Inflectible::getSingular(), Inflectible::getPlural(), Inflectible::getIrregular(), Uninflected::getSingular(), Uninflected::getPlural()] as $rules) {
    foreach ($rules as $key => $rule) {
        $held = $held && is_int($key);
    }
}

return $held;
