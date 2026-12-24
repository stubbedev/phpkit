<?php

namespace App\Versions;

use ArrayObject;
use DOMDocument;
use DOMNodeList;
use FFI\CType;
use ImagickPixel;
use PDO;
use SNMP;
use SplFixedArray;
use tidyNode;
use XSLTProcessor;

function introduced(CType $type, SNMP $snmp, tidyNode $node, XSLTProcessor $processor): void
{
    $type->getKind();
    echo CType::TYPE_VOID;
    $snmp->setOidOutputFormat(1);
    $snmp->setStringOutputFormat(1);
    $node->getNextSibling();
    $node->getPreviousSibling();
    $processor->registerPHPFunctionNS('urn:app', 'name', 'strtoupper');
    echo $processor->maxTemplateDepth;
}

function pixel(ImagickPixel $pixel): string
{
    return $pixel->clone()->getColorAsString();
}

function undeclaredParameters(PDO $connection, DOMDocument $document): void
{
    $connection->query('select 1');
    $connection->query('select 1', PDO::FETCH_ASSOC);
    $connection->query();
    $document->saveHTML($document);
    $document->saveHTML('html');
    $document->saveHTML($document, 1);
    $document->save('file.xml', 1);
}

/**
 * @param DOMNodeList<\DOMElement> $nodes
 * @param ArrayObject<string, int> $numbers
 * @param SplFixedArray<int> $fixed
 */
function elements(DOMNodeList $nodes, ArrayObject $numbers, SplFixedArray $fixed): void
{
    printf($nodes->getIterator());
    printf($numbers->offsetGet('one'));
    printf($fixed->offsetGet(1));
}

function laterConstant(): string
{
    return \defined('AF_PACKET') ? \constant('AF_PACKET') : '';
}
