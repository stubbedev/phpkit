<?php

namespace App\BuiltinMethods;

use DOMCharacterData;
use DOMDocument;
use DOMDocumentFragment;
use DOMElement;
use DOMNamedNodeMap;
use DOMNode;
use DOMNodeList;
use finfo;
use IntlBreakIterator;
use mysqli_result;
use PDO;
use PDOStatement;
use ResourceBundle;
use SimpleXMLElement;
use SoapClient;
use SoapHeader;
use SoapParam;
use SoapServer;
use SoapVar;
use SplFileInfo;
use SplObjectStorage;

class Connection extends PDO
{
    public function pgsqlGetPid(): string
    {
        return 'none';
    }

    public function sqliteCreateCollation(int $name): bool
    {
        return $name > 0;
    }
}

final class SleepingConnection extends PDO
{
    public function __sleep()
    {
        return [];
    }

    public function __wakeup()
    {
    }
}

final class Statement extends PDOStatement
{
    public function __wakeup(): void
    {
    }
}

final class Client extends SoapClient
{
    /** @param array<string, mixed> $options */
    public function __construct(string $endpoint, array $options = [])
    {
        parent::__construct(null, $options);
        $this->endpoint = $endpoint;
    }

    public string $endpoint;
}

final class Orphan extends SoapClient
{
    public function __construct()
    {
    }
}

final class Header extends SoapHeader
{
    public function __construct()
    {
        parent::__construct('urn:app');
    }
}

final class File extends SplFileInfo
{
    public function __wakeup(): void
    {
        parent::__wakeup();
    }
}

final class Element extends SimpleXMLElement
{
    public function title(): string
    {
        return $this->current()->title();
    }
}

function database(PDO $pdo): void
{
    $pdo->pgsqlCopyFromArray('users', ['1']);
    $pdo->pgsqlCopyFromArray('users');
    $pdo->pgsqlCopyFromFile('users', '/tmp/users', ',', 'NULL', 'id');
    $pdo->pgsqlCopyToFile('users', 1);
    $pdo->pgsqlLOBOpen('1', 'rb');
    $pdo->pgsqlLOBUnlink('1');
    $pdo->sqliteCreateFunction('md5rev', static function (string $value): string {
        return strrev(md5($value));
    }, 1);
    $pdo->sqliteCreateAggregate('total', 'array_sum');
    $pdo->sqliteCreateCollation('natural', 'missing_function');
    $pdo->pgsqlCopyFromNowhere('users');
}

/** @return list<string> */
function copied(PDO $pdo): array
{
    return $pdo->pgsqlCopyToArray('users');
}

/** @return array<mixed> */
function notifications(PDO $pdo): array
{
    return $pdo->pgsqlGetNotify(PDO::FETCH_ASSOC, 'soon');
}

function objects(PDO $pdo): string
{
    return $pdo->pgsqlLOBCreate();
}

function processId(PDO $pdo): string
{
    return $pdo->pgsqlGetPid();
}

function soap(): void
{
    new SoapClient(null);
    new SoapClient();
    new SoapClient('service.wsdl', ['trace' => true], 1);
    new SoapServer(null, ['uri' => 'urn:app']);
    new SoapServer();
    new SoapHeader('urn:app', 'Token');
    new SoapHeader('urn:app', 'Token', 'secret', true, SOAP_ACTOR_NEXT);
    new SoapHeader('urn:app');
    new SoapParam('value', 'name');
    new SoapParam('value');
    new SoapVar('value', XSD_STRING);
    new SoapVar('value', null);
    new SoapVar('value', 'string');
}

function mime(string $contents): string
{
    new finfo('mime');

    return (string) (new finfo(FILEINFO_MIME_TYPE))->buffer($contents);
}

function xml(SimpleXMLElement $element): void
{
    if (isset($element['id'])) {
        unset($element['id']);
    }
    $element['id'] = 'one';
    $element['id'] = [];
    $element->offsetSet('id', 'two');
    $element->offsetSet('id', []);
    $element->offsetUnset('id');
    $element->offsetUnset();
    foreach ($element as $name => $child) {
        printf($name);
        $child->asXML();
        $child->missing();
    }
}

function identifier(SimpleXMLElement $element): int
{
    if (!$element->offsetExists('id')) {
        return 0;
    }

    return $element->offsetGet('id');
}

function attribute(SimpleXMLElement $element): string
{
    return (string) $element['id'];
}

function walked(SimpleXMLElement $element): void
{
    $element->rewind();
    $element->next();
    if ($element->valid()) {
        $element->current()->asXML();
    }
}

function dom(DOMDocument $document, DOMElement $element, DOMDocumentFragment $fragment, DOMCharacterData $text): void
{
    $document->append($element, 'text');
    $document->prepend($element);
    $element->append('a', 'b');
    $element->prepend();
    $element->after($text);
    $element->before($text);
    $element->replaceWith($text);
    $element->remove();
    $element->remove(1);
    $fragment->append($element);
    $fragment->prepend($element);
    $text->after($element);
    $text->before($element);
    $text->replaceWith($element);
    $text->remove();
    $element->replaceChildren($text);
}

function compared(DOMNode $node, DOMNode $other): bool
{
    return $node->isEqualNode($other) && $node->compareDocumentPosition($other) === 0;
}

/** @param DOMNodeList<DOMElement> $nodes */
function nodes(DOMNodeList $nodes): void
{
    foreach ($nodes->getIterator() as $node) {
        $node->getAttribute('id');
        $node->missing();
    }
}

/** @param DOMNamedNodeMap<\DOMAttr> $attributes */
function attributes(DOMNamedNodeMap $attributes): void
{
    foreach ($attributes->getIterator() as $attribute) {
        printf($attribute->value);
    }
}

function iterators(IntlBreakIterator $breaks, ResourceBundle $bundle, mysqli_result $result): void
{
    iterator_count($breaks->getIterator());
    iterator_count($bundle->getIterator());
    iterator_count($result->getIterator());
}

/** @param SplObjectStorage<DOMNode, null> $storage */
function sought(SplObjectStorage $storage): void
{
    $storage->seek(1);
}

function connected(PDOStatement $statement): void
{
    $statement->connect();
    $statement->disconnect();
}
