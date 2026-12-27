<?php

namespace XmlAttributes;

final class Element extends \SimpleXMLElement
{
}

function attributes(\SimpleXMLElement $x): string
{
    $all = '';
    foreach ($x->child as $c) {
        $all .= (string) $c['name'] . (int) $c['size'];
    }

    return $all . $x->child['a']['b'];
}

function named(\SimpleXMLElement $x, Element $own): string
{
    return $x->child['a']->getName() . $x->a->b['c']['d']->getName() . $x['a']->getName() . $own['a']->getName();
}

function deep(\SimpleXMLElement $x): string
{
    return (string) $x['a']['b'];
}

function present(\SimpleXMLElement $x): string
{
    return isset($x['a']) ? $x['a']->getName() : '';
}
