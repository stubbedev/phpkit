package analyzer

import "iter"

const (
	idVariableUndefined                 = "variable.undefined"
	idClassNotFound                     = "class.notFound"
	idInterfaceNotFound                 = "interface.notFound"
	idTraitNotFound                     = "trait.notFound"
	idFunctionNotFound                  = "function.notFound"
	idMethodNotFound                    = "method.notFound"
	idStaticMethodNotFound              = "staticMethod.notFound"
	idPropertyNotFound                  = "property.notFound"
	idStaticPropertyNotFound            = "staticProperty.notFound"
	idClassConstantNotFound             = "classConstant.notFound"
	idConstantNotFound                  = "constant.notFound"
	idArgumentsCount                    = "arguments.count"
	idArgumentType                      = "argument.type"
	idReturnType                        = "return.type"
	idMethodNonObject                   = "method.nonObject"
	idStaticMethodNonObject             = "staticMethod.nonObject"
	idPropertyNonObject                 = "property.nonObject"
	idStaticPropertyNonObject           = "staticProperty.nonObject"
	idClassConstantNonObject            = "classConstant.nonObject"
	idVarTagNativeType                  = "varTag.nativeType"
	idPhpDocParseError                  = "phpDoc.parseError"
	idParameterUnresolvableType         = "parameter.unresolvableType"
	idReturnUnresolvableType            = "return.unresolvableType"
	idPropertyUnresolvableType          = "property.unresolvableType"
	idVarTagUnresolvableType            = "varTag.unresolvableType"
	idIgnoreUnmatched                   = "ignore.unmatched"
	idReturnMissing                     = "return.missing"
	idDeadCodeUnreachable               = "deadCode.unreachable"
	idIfAlwaysTrue                      = "if.alwaysTrue"
	idIfAlwaysFalse                     = "if.alwaysFalse"
	idElseIfAlwaysTrue                  = "elseif.alwaysTrue"
	idElseIfAlwaysFalse                 = "elseif.alwaysFalse"
	idTernaryAlwaysTrue                 = "ternary.alwaysTrue"
	idTernaryAlwaysFalse                = "ternary.alwaysFalse"
	idBooleanAndAlwaysTrue              = "booleanAnd.alwaysTrue"
	idBooleanAndAlwaysFalse             = "booleanAnd.alwaysFalse"
	idBooleanOrAlwaysTrue               = "booleanOr.alwaysTrue"
	idBooleanOrAlwaysFalse              = "booleanOr.alwaysFalse"
	idBooleanAndLeftAlwaysTrue          = "booleanAnd.leftAlwaysTrue"
	idArrayValuesEmpty                  = "arrayValues.empty"
	idArrayValuesList                   = "arrayValues.list"
	idBooleanAndLeftAlwaysFalse         = "booleanAnd.leftAlwaysFalse"
	idBooleanAndRightAlwaysTrue         = "booleanAnd.rightAlwaysTrue"
	idBooleanAndRightAlwaysFalse        = "booleanAnd.rightAlwaysFalse"
	idBooleanOrLeftAlwaysTrue           = "booleanOr.leftAlwaysTrue"
	idBooleanOrLeftAlwaysFalse          = "booleanOr.leftAlwaysFalse"
	idBooleanOrRightAlwaysTrue          = "booleanOr.rightAlwaysTrue"
	idBooleanOrRightAlwaysFalse         = "booleanOr.rightAlwaysFalse"
	idBooleanNotAlwaysTrue              = "booleanNot.alwaysTrue"
	idBooleanNotAlwaysFalse             = "booleanNot.alwaysFalse"
	idIdenticalAlwaysTrue               = "identical.alwaysTrue"
	idIdenticalAlwaysFalse              = "identical.alwaysFalse"
	idNotIdenticalAlwaysTrue            = "notIdentical.alwaysTrue"
	idNotIdenticalAlwaysFalse           = "notIdentical.alwaysFalse"
	idEqualAlwaysTrue                   = "equal.alwaysTrue"
	idEqualAlwaysFalse                  = "equal.alwaysFalse"
	idNotEqualAlwaysTrue                = "notEqual.alwaysTrue"
	idNotEqualAlwaysFalse               = "notEqual.alwaysFalse"
	idInstanceofAlwaysTrue              = "instanceof.alwaysTrue"
	idInstanceofAlwaysFalse             = "instanceof.alwaysFalse"
	idFunctionAlreadyNarrowed           = "function.alreadyNarrowedType"
	idFunctionImpossible                = "function.impossibleType"
	idMethodAlreadyNarrowed             = "method.alreadyNarrowedType"
	idMethodImpossible                  = "method.impossibleType"
	idStaticMethodAlreadyNarrowed       = "staticMethod.alreadyNarrowedType"
	idStaticMethodImpossible            = "staticMethod.impossibleType"
	idMatchUnhandled                    = "match.unhandled"
	idMethodPrivate                     = "method.private"
	idMethodProtected                   = "method.protected"
	idStaticMethodPrivate               = "staticMethod.private"
	idStaticMethodProtected             = "staticMethod.protected"
	idPropertyPrivate                   = "property.private"
	idPropertyProtected                 = "property.protected"
	idAssignPropertyPrivateSet          = "assign.propertyPrivateSet"
	idAssignPropertyProtectedSet        = "assign.propertyProtectedSet"
	idStaticPropertyPrivate             = "staticProperty.private"
	idStaticPropertyProtected           = "staticProperty.protected"
	idAssignStaticPropertyPrivateSet    = "assign.staticPropertyPrivateSet"
	idAssignStaticPropertyProtectedSet  = "assign.staticPropertyProtectedSet"
	idClassConstantPrivate              = "classConstant.private"
	idClassConstantProtected            = "classConstant.protected"
	idStaticMethodNonStatic             = "staticMethod.nonStatic"
	idReadOnlyOutOfClass                = "property.readOnlyAssignOutOfClass"
	idReadOnlyNotInConstructor          = "property.readOnlyAssignNotInConstructor"
	idAssignPropertyType                = "assign.propertyType"
	idNewAbstract                       = "new.abstract"
	idNewInterface                      = "new.interface"
	idNewEnum                           = "new.enum"
	idNewNoConstructor                  = "new.noConstructor"
	idNewPrivateConstructor             = "new.privateConstructor"
	idNewProtectedConstructor           = "new.protectedConstructor"
	idChildParameterType                = "method.childParameterType"
	idChildReturnType                   = "method.childReturnType"
	idParentMethodFinal                 = "method.parentMethodFinal"
	idExtendsFinalClass                 = "class.extendsFinalClass"
	idArgumentUnknown                   = "argument.unknown"
	idOffsetNotFound                    = "offsetAccess.notFound"
	idOffsetNonAccessible               = "offsetAccess.nonOffsetAccessible"
	idBinaryOpInvalid                   = "binaryOp.invalid"
	idAssignOpInvalid                   = "assignOp.invalid"
	idEchoNonString                     = "echo.nonString"
	idPrintNonString                    = "print.nonString"
	idCastInt                           = "cast.int"
	idCastDouble                        = "cast.double"
	idCastString                        = "cast.string"
	idEncapsedStringPart                = "encapsedStringPart.nonString"
	idGeneratorValueType                = "generator.valueType"
	idGeneratorKeyType                  = "generator.keyType"
	idParameterPhpDocType               = "parameter.phpDocType"
	idReturnPhpDocType                  = "return.phpDocType"
	idMissingGenerics                   = "missingType.generics"
	idMissingIterableValue              = "missingType.iterableValue"
	idMissingParameter                  = "missingType.parameter"
	idMissingReturn                     = "missingType.return"
	idMissingProperty                   = "missingType.property"
	idNewStatic                         = "new.static"
	idGenericsVariance                  = "generics.variance"
	idFunctionVoid                      = "function.void"
	idMethodVoid                        = "method.void"
	idStaticMethodVoid                  = "staticMethod.void"
	idCallableVoid                      = "callable.void"
	idReturnVoid                        = "return.void"
	idReturnEmpty                       = "return.empty"
	idReturnNever                       = "return.never"
	idParameterNotFound                 = "parameter.notFound"
	idSmallerAlwaysTrue                 = "smaller.alwaysTrue"
	idSmallerAlwaysFalse                = "smaller.alwaysFalse"
	idSmallerOrEqualAlwaysTrue          = "smallerOrEqual.alwaysTrue"
	idSmallerOrEqualAlwaysFalse         = "smallerOrEqual.alwaysFalse"
	idGreaterAlwaysTrue                 = "greater.alwaysTrue"
	idGreaterAlwaysFalse                = "greater.alwaysFalse"
	idGreaterOrEqualAlwaysTrue          = "greaterOrEqual.alwaysTrue"
	idGreaterOrEqualAlwaysFalse         = "greaterOrEqual.alwaysFalse"
	idForeachNonIterable                = "foreach.nonIterable"
	idCallableNonCallable               = "callable.nonCallable"
	idThrowNotThrowable                 = "throw.notThrowable"
	idUnaryOpInvalid                    = "unaryOp.invalid"
	idEqualInvalid                      = "equal.invalid"
	idNotEqualInvalid                   = "notEqual.invalid"
	idSmallerInvalid                    = "smaller.invalid"
	idSmallerOrEqualInvalid             = "smallerOrEqual.invalid"
	idGreaterInvalid                    = "greater.invalid"
	idGreaterOrEqualInvalid             = "greaterOrEqual.invalid"
	idSpaceshipInvalid                  = "spaceship.invalid"
	idNullCoalesceVariable              = "nullCoalesce.variable"
	idNullCoalesceOffset                = "nullCoalesce.offset"
	idNullCoalesceExpr                  = "nullCoalesce.expr"
	idParameterDefaultValue             = "parameter.defaultValue"
	idPropertyDefaultValue              = "property.defaultValue"
	idArgumentTemplateType              = "argument.templateType"
	idGenericsNotSubtype                = "generics.notSubtype"
	idOffsetInvalidOffset               = "offsetAccess.invalidOffset"
	idClassMissingExtends               = "class.missingExtends"
	idClassMissingImplements            = "class.missingImplements"
	idClassDisallowedSubtype            = "class.disallowedSubtype"
	idInterfaceDisallowedSubtype        = "interface.disallowedSubtype"
	idEnumDisallowedSubtype             = "enum.disallowedSubtype"
	idFunctionResultUnused              = "function.resultUnused"
	idFunctionResultDiscarded           = "function.resultDiscarded"
	idMethodResultDiscarded             = "method.resultDiscarded"
	idStaticResultDiscarded             = "staticMethod.resultDiscarded"
	idCallableResultDiscarded           = "callable.resultDiscarded"
	idFunctionInVoidCast                = "function.inVoidCast"
	idMethodInVoidCast                  = "method.inVoidCast"
	idStaticMethodInVoidCast            = "staticMethod.inVoidCast"
	idCallableInVoidCast                = "callable.inVoidCast"
	idAttributeTarget                   = "attribute.target"
	idTraitUnused                       = "trait.unused"
	idReturnUnusedType                  = "return.unusedType"
	idNullsafeNeverNull                 = "nullsafe.neverNull"
	idGenericsLessTypes                 = "generics.lessTypes"
	idMethodResultUnused                = "method.resultUnused"
	idStaticMethodResultUnused          = "staticMethod.resultUnused"
	idNewResultUnused                   = "new.resultUnused"
	idExprResultUnused                  = "expr.resultUnused"
	idCatchNeverThrown                  = "catch.neverThrown"
	idCatchAlreadyCaught                = "catch.alreadyCaught"
	idTypeAliasCircular                 = "typeAlias.circular"
	idThrowsUnusedType                  = "throws.unusedType"
	idThrowsNotThrowable                = "throws.notThrowable"
	idThrowsVoid                        = "throws.void"
	idPropertyGetHookNoRead             = "propertyGetHook.noRead"
	idImpureFunctionCall                = "impure.functionCall"
	idImpureMethodCall                  = "impure.methodCall"
	idParameterImplicitlyNullable       = "parameter.implicitlyNullable"
	idNullCoalesceProperty              = "nullCoalesce.property"
	idNullCoalesceInitializedProperty   = "nullCoalesce.initializedProperty"
	idIssetVariable                     = "isset.variable"
	idIssetOffset                       = "isset.offset"
	idIssetProperty                     = "isset.property"
	idIssetInitializedProperty          = "isset.initializedProperty"
	idIssetExpr                         = "isset.expr"
	idEmptyVariable                     = "empty.variable"
	idEmptyOffset                       = "empty.offset"
	idEmptyProperty                     = "empty.property"
	idEmptyInitializedProperty          = "empty.initializedProperty"
	idEmptyExpr                         = "empty.expr"
	idInstanceofInvalidExprType         = "instanceof.invalidExprType"
	idVarTagVariableNotFound            = "varTag.variableNotFound"
	idVarTagDifferentVariable           = "varTag.differentVariable"
	idGenericsRequiredTypeAfterOptional = "generics.requiredTypeAfterOptional"
	idPropertyPhpDocType                = "property.phpDocType"
	idPropertyOnlyWritten               = "property.onlyWritten"
	idPropertyUnused                    = "property.unused"
	idPropertyNeverRead                 = "property.neverRead"
	idPropertyOnlyRead                  = "property.onlyRead"
	idPropertyNeverWritten              = "property.neverWritten"
	idGenericsNotGeneric                = "generics.notGeneric"
	idGenericsMoreTypes                 = "generics.moreTypes"
	idOffsetNonArray                    = "offsetAccess.nonArray"
	idOffsetAssignDim                   = "offsetAssign.dimType"
	idOffsetAssignValue                 = "offsetAssign.valueType"
	idGenericsNotCompatible             = "generics.notCompatible"
	idRegexpPattern                     = "regexp.pattern"
	idStaticAsymmetricVisibility        = "property.staticAsymmetricVisibility"
	idUnsetOffset                       = "unset.offset"
	idForeachEmptyArray                 = "foreach.emptyArray"
	idArrayUnpackNonIterable            = "arrayUnpacking.nonIterable"
	idArgumentUnpackNonIterable         = "argument.unpackNonIterable"
	idArgumentUnresolvableType          = "argument.unresolvableType"
	idAssignUnused                      = "assign.unused"
	idAssignOverwritten                 = "assign.overwritten"
	idPreIncType                        = "preInc.type"
	idPostIncType                       = "postInc.type"
	idPreDecType                        = "preDec.type"
	idPostDecType                       = "postDec.type"
	idMagicOutOfClass                   = "magicConstant.outOfClass"
	idMagicOutOfTrait                   = "magicConstant.outOfTrait"
	idMagicOutOfFunction                = "magicConstant.outOfFunction"
	idMagicOutOfNamespace               = "magicConstant.outOfNamespace"
	idBooleanAndResultUnused            = "booleanAnd.resultUnused"
	idBooleanOrResultUnused             = "booleanOr.resultUnused"
	idLogicalAndResultUnused            = "logicalAnd.resultUnused"
	idLogicalOrResultUnused             = "logicalOr.resultUnused"
	idLogicalXorResultUnused            = "logicalXor.resultUnused"
	idTernaryResultUnused               = "ternary.resultUnused"
)

type identifier struct {
	name  string
	codes []Code
}

var (
	undefinedVariable = []Code{UndefinedVariable, PossiblyUndefinedVariable}
	nonExistentClass  = []Code{NonExistentClass}
	nonExistentMethod = []Code{NonExistentMethod, NonExistentMagicMethod}
	nonExistentProp   = []Code{NonExistentProperty}
	argumentCount     = []Code{TooFewArguments, TooManyArguments}
	argumentType      = []Code{InvalidArgument, PossiblyInvalidArgument, UncastableArrayValues}
	returnType        = []Code{InvalidReturnStatement, PossiblyInvalidReturnStatement}
	methodOnNonObject = []Code{NullMethodCall, PossiblyNullMethodCall, InvalidMethodCall, PossiblyInvalidMethodCall, MixedMethodCall}
	readOnNonObject   = []Code{NullPropertyAccess, PossiblyNullPropertyAccess, InvalidPropertyAccess, PossiblyInvalidPropertyAccess, MixedPropertyAccess}
	invalidDocblock   = []Code{InvalidDocblock}
)

var phpstanIdentifiers = []identifier{
	{idVariableUndefined, undefinedVariable},
	{idClassNotFound, nonExistentClass},
	{idInterfaceNotFound, nonExistentClass},
	{idTraitNotFound, nonExistentClass},
	{idFunctionNotFound, []Code{NonExistentFunction}},
	{idMethodNotFound, nonExistentMethod},
	{idStaticMethodNotFound, nonExistentMethod},
	{idPropertyNotFound, nonExistentProp},
	{idStaticPropertyNotFound, nonExistentProp},
	{idClassConstantNotFound, []Code{NonExistentClassConstant}},
	{idConstantNotFound, []Code{NonExistentConstant}},
	{idArgumentsCount, argumentCount},
	{idArgumentType, argumentType},
	{idReturnType, returnType},
	{idMethodNonObject, methodOnNonObject},
	{idStaticMethodNonObject, methodOnNonObject},
	{idPropertyNonObject, readOnNonObject},
	{idStaticPropertyNonObject, readOnNonObject},
	{idClassConstantNonObject, []Code{InvalidClassConstantFetch, PossiblyNullClassConstantFetch, MixedClassConstantFetch}},
	{idVarTagNativeType, []Code{MismatchingDocblockVarType}},
	{idPhpDocParseError, invalidDocblock},
	{idParameterUnresolvableType, invalidDocblock},
	{idReturnUnresolvableType, invalidDocblock},
	{idPropertyUnresolvableType, invalidDocblock},
	{idVarTagUnresolvableType, invalidDocblock},
	{idIgnoreUnmatched, []Code{UnusedPragma}},
	{idReturnMissing, []Code{MissingReturnStatement}},
	{idDeadCodeUnreachable, []Code{UnreachableCode}},
	{idIfAlwaysTrue, []Code{RedundantCondition}},
	{idIfAlwaysFalse, []Code{ImpossibleCondition}},
	{idElseIfAlwaysTrue, []Code{RedundantCondition}},
	{idElseIfAlwaysFalse, []Code{ImpossibleCondition}},
	{idTernaryAlwaysTrue, []Code{RedundantCondition}},
	{idTernaryAlwaysFalse, []Code{ImpossibleCondition}},
	{idBooleanAndAlwaysTrue, []Code{RedundantCondition}},
	{idBooleanAndAlwaysFalse, []Code{ImpossibleCondition}},
	{idBooleanOrAlwaysTrue, []Code{RedundantCondition}},
	{idBooleanOrAlwaysFalse, []Code{ImpossibleCondition}},
	{idBooleanAndLeftAlwaysTrue, []Code{RedundantCondition}},
	{idArrayValuesEmpty, []Code{ArrayValuesOfEmpty}},
	{idArrayValuesList, []Code{ArrayValuesOfList}},
	{idBooleanAndLeftAlwaysFalse, []Code{ImpossibleCondition}},
	{idBooleanAndRightAlwaysTrue, []Code{RedundantCondition}},
	{idBooleanAndRightAlwaysFalse, []Code{ImpossibleCondition}},
	{idBooleanOrLeftAlwaysTrue, []Code{RedundantCondition}},
	{idBooleanOrLeftAlwaysFalse, []Code{ImpossibleCondition}},
	{idBooleanOrRightAlwaysTrue, []Code{RedundantCondition}},
	{idBooleanOrRightAlwaysFalse, []Code{ImpossibleCondition}},
	{idBooleanNotAlwaysTrue, []Code{RedundantCondition}},
	{idBooleanNotAlwaysFalse, []Code{ImpossibleCondition}},
	{idIdenticalAlwaysTrue, []Code{RedundantCondition}},
	{idIdenticalAlwaysFalse, []Code{ImpossibleCondition}},
	{idNotIdenticalAlwaysTrue, []Code{RedundantCondition}},
	{idNotIdenticalAlwaysFalse, []Code{ImpossibleCondition}},
	{idEqualAlwaysTrue, []Code{RedundantCondition}},
	{idEqualAlwaysFalse, []Code{ImpossibleCondition}},
	{idNotEqualAlwaysTrue, []Code{RedundantCondition}},
	{idNotEqualAlwaysFalse, []Code{ImpossibleCondition}},
	{idInstanceofAlwaysTrue, []Code{RedundantCondition}},
	{idInstanceofAlwaysFalse, []Code{ImpossibleCondition}},
	{idFunctionAlreadyNarrowed, []Code{RedundantCondition}},
	{idFunctionImpossible, []Code{ImpossibleCondition}},
	{idMethodAlreadyNarrowed, []Code{RedundantCondition}},
	{idMethodImpossible, []Code{ImpossibleCondition}},
	{idStaticMethodAlreadyNarrowed, []Code{RedundantCondition}},
	{idStaticMethodImpossible, []Code{ImpossibleCondition}},
	{idMatchUnhandled, []Code{MatchNotExhaustive}},
	{idMethodPrivate, []Code{InaccessibleMethod}},
	{idMethodProtected, []Code{InaccessibleMethod}},
	{idStaticMethodPrivate, []Code{InaccessibleMethod}},
	{idStaticMethodProtected, []Code{InaccessibleMethod}},
	{idPropertyPrivate, []Code{InaccessibleProperty}},
	{idPropertyProtected, []Code{InaccessibleProperty}},
	{idAssignPropertyPrivateSet, []Code{InaccessibleProperty}},
	{idAssignPropertyProtectedSet, []Code{InaccessibleProperty}},
	{idStaticPropertyPrivate, []Code{InaccessibleProperty}},
	{idStaticPropertyProtected, []Code{InaccessibleProperty}},
	{idAssignStaticPropertyPrivateSet, []Code{InaccessibleProperty}},
	{idAssignStaticPropertyProtectedSet, []Code{InaccessibleProperty}},
	{idClassConstantPrivate, []Code{InaccessibleClassConstant}},
	{idClassConstantProtected, []Code{InaccessibleClassConstant}},
	{idStaticMethodNonStatic, []Code{StaticCallToInstanceMethod}},
	{idReadOnlyOutOfClass, []Code{ReadonlyPropertyWrite}},
	{idReadOnlyNotInConstructor, []Code{ReadonlyPropertyWrite}},
	{idAssignPropertyType, []Code{InvalidPropertyAssignmentValue, PossiblyInvalidPropertyAssignmentValue}},
	{idNewAbstract, []Code{AbstractInstantiation}},
	{idNewInterface, []Code{InterfaceInstantiation}},
	{idNewEnum, []Code{EnumInstantiation}},
	{idNewNoConstructor, []Code{TooManyArguments}},
	{idNewPrivateConstructor, []Code{InaccessibleMethod}},
	{idNewProtectedConstructor, []Code{InaccessibleMethod}},
	{idChildParameterType, []Code{IncompatibleParameterType}},
	{idChildReturnType, []Code{IncompatibleReturnType}},
	{idParentMethodFinal, []Code{OverrideFinalMethod}},
	{idExtendsFinalClass, []Code{ExtendFinalClass}},
	{idArgumentUnknown, []Code{InvalidNamedArgument}},
	{idOffsetNotFound, []Code{UndefinedArrayIndex, PossiblyUndefinedArrayIndex}},
	{idOffsetNonAccessible, []Code{InvalidArrayAccess, MixedArrayAccess}},
	{idBinaryOpInvalid, []Code{InvalidOperand}},
	{idAssignOpInvalid, []Code{InvalidOperand}},
	{idEchoNonString, []Code{ArrayToStringConversion, MixedConversion}},
	{idPrintNonString, []Code{ArrayToStringConversion, MixedConversion}},
	{idCastString, []Code{ArrayToStringConversion, MixedConversion}},
	{idCastInt, []Code{MixedConversion}},
	{idCastDouble, []Code{MixedConversion}},
	{idEncapsedStringPart, []Code{ArrayToStringConversion, MixedConversion}},
	{idGeneratorValueType, []Code{InvalidYield}},
	{idGeneratorKeyType, []Code{InvalidYield}},
	{idParameterPhpDocType, []Code{MismatchingDocblockParamType}},
	{idReturnPhpDocType, []Code{MismatchingDocblockReturnType}},
	{idMissingGenerics, []Code{MissingTemplateParameter, MissingTypeArguments}},
	{idMissingIterableValue, []Code{MissingIterableValueType}},
	{idMissingParameter, []Code{MissingParameterType}},
	{idMissingReturn, []Code{MissingReturnType}},
	{idMissingProperty, []Code{MissingPropertyType}},
	{idNewStatic, []Code{UnsafeNewStatic}},
	{idGenericsVariance, []Code{TemplateVarianceViolation}},
	{idFunctionVoid, []Code{VoidResultUsed}},
	{idMethodVoid, []Code{VoidResultUsed}},
	{idStaticMethodVoid, []Code{VoidResultUsed}},
	{idCallableVoid, []Code{VoidResultUsed}},
	{idReturnVoid, []Code{VoidReturnValue}},
	{idReturnEmpty, []Code{EmptyReturn}},
	{idReturnNever, []Code{NeverReturnStatement}},
	{idParameterNotFound, []Code{UnknownParamTag}},
	{idSmallerAlwaysTrue, []Code{RedundantCondition}},
	{idSmallerAlwaysFalse, []Code{ImpossibleCondition}},
	{idSmallerOrEqualAlwaysTrue, []Code{RedundantCondition}},
	{idSmallerOrEqualAlwaysFalse, []Code{ImpossibleCondition}},
	{idGreaterAlwaysTrue, []Code{RedundantCondition}},
	{idGreaterAlwaysFalse, []Code{ImpossibleCondition}},
	{idGreaterOrEqualAlwaysTrue, []Code{RedundantCondition}},
	{idGreaterOrEqualAlwaysFalse, []Code{ImpossibleCondition}},
	{idForeachNonIterable, []Code{InvalidIterator, PossiblyInvalidIterator, MixedIterator}},
	{idCallableNonCallable, []Code{InvalidFunctionCall, PossiblyInvalidFunctionCall}},
	{idThrowNotThrowable, []Code{InvalidThrow, PossiblyInvalidThrow}},
	{idUnaryOpInvalid, []Code{InvalidUnaryOperand}},
	{idEqualInvalid, []Code{InvalidComparison}},
	{idNotEqualInvalid, []Code{InvalidComparison}},
	{idSmallerInvalid, []Code{InvalidComparison}},
	{idSmallerOrEqualInvalid, []Code{InvalidComparison}},
	{idGreaterInvalid, []Code{InvalidComparison}},
	{idGreaterOrEqualInvalid, []Code{InvalidComparison}},
	{idSpaceshipInvalid, []Code{InvalidComparison}},
	{idNullCoalesceVariable, []Code{NonNullableCoalesce, ImpossibleCoalesce}},
	{idNullCoalesceOffset, []Code{NonNullableCoalesce, AbsentCoalescedOffset, ImpossibleCoalesce}},
	{idNullCoalesceExpr, []Code{NonNullableCoalesce, ImpossibleCoalesce}},
	{idParameterDefaultValue, []Code{InvalidParamDefault}},
	{idPropertyDefaultValue, []Code{InvalidPropertyDefault}},
	{idArgumentTemplateType, []Code{UnresolvableTemplate}},
	{idGenericsNotSubtype, []Code{TemplateArgumentOutOfBound, AliasTypeArgumentOutOfBound}},
	{idOffsetInvalidOffset, []Code{InvalidArrayOffset, PossiblyInvalidArrayOffset}},
	{idClassMissingExtends, []Code{MissingRequiredAncestor}},
	{idClassMissingImplements, []Code{MissingRequiredAncestor}},
	{idClassDisallowedSubtype, []Code{DisallowedSubtype}},
	{idInterfaceDisallowedSubtype, []Code{DisallowedSubtype}},
	{idEnumDisallowedSubtype, []Code{DisallowedSubtype}},
	{idFunctionResultUnused, []Code{UnusedPureResult}},
	{idMethodResultUnused, []Code{UnusedPureResult}},
	{idStaticMethodResultUnused, []Code{UnusedPureResult}},
	{idNewResultUnused, []Code{UnusedPureResult}},
	{idExprResultUnused, []Code{UnusedPureResult, UnusedExpression}},
	{idImpureFunctionCall, []Code{ImpureFunctionCall}},
	{idImpureMethodCall, []Code{ImpureFunctionCall}},
	{idFunctionResultDiscarded, []Code{DiscardedResult}},
	{idMethodResultDiscarded, []Code{DiscardedResult}},
	{idStaticResultDiscarded, []Code{DiscardedResult}},
	{idCallableResultDiscarded, []Code{DiscardedResult}},
	{idFunctionInVoidCast, []Code{UselessVoidCast}},
	{idMethodInVoidCast, []Code{UselessVoidCast}},
	{idStaticMethodInVoidCast, []Code{UselessVoidCast}},
	{idCallableInVoidCast, []Code{UselessVoidCast}},
	{idAttributeTarget, []Code{InvalidNoDiscard}},
	{idTraitUnused, []Code{TraitUnused}},
	{idReturnUnusedType, []Code{TooWideReturnType}},
	{idNullsafeNeverNull, []Code{UnnecessaryNullsafe}},
	{idGenericsLessTypes, []Code{IncompleteTypeArguments}},
	{idCatchNeverThrown, []Code{DeadCatch}},
	{idCatchAlreadyCaught, []Code{AlreadyCaught}},
	{idTypeAliasCircular, []Code{CircularTypeAlias}},
	{idThrowsUnusedType, []Code{TooWideThrowsType}},
	{idThrowsNotThrowable, []Code{InvalidThrowsTag}},
	{idThrowsVoid, []Code{ThrowsVoidViolated}},
	{idPropertyGetHookNoRead, []Code{GetHookNoRead}},
	{idParameterImplicitlyNullable, []Code{ImplicitlyNullableParameter}},
	{idNullCoalesceProperty, []Code{NonNullableCoalesce, ImpossibleCoalesce}},
	{idNullCoalesceInitializedProperty, []Code{NonNullableCoalesce, ImpossibleCoalesce}},
	{idIssetVariable, []Code{RedundantIsset, ImpossibleIsset}},
	{idIssetOffset, []Code{RedundantIsset, ImpossibleIsset}},
	{idIssetProperty, []Code{RedundantIsset, ImpossibleIsset}},
	{idIssetInitializedProperty, []Code{RedundantIsset, ImpossibleIsset}},
	{idIssetExpr, []Code{RedundantIsset, ImpossibleIsset}},
	{idEmptyVariable, []Code{RedundantEmpty, ImpossibleEmpty}},
	{idEmptyOffset, []Code{RedundantEmpty, ImpossibleEmpty}},
	{idEmptyProperty, []Code{RedundantEmpty, ImpossibleEmpty}},
	{idEmptyInitializedProperty, []Code{RedundantEmpty, ImpossibleEmpty}},
	{idEmptyExpr, []Code{RedundantEmpty, ImpossibleEmpty}},
	{idInstanceofInvalidExprType, []Code{InvalidInstanceOf}},
	{idVarTagVariableNotFound, []Code{UnknownVarTagVariable}},
	{idVarTagDifferentVariable, []Code{UnknownVarTagVariable}},
	{idGenericsRequiredTypeAfterOptional, []Code{RequiredTemplateAfterOptional}},
	{idPropertyPhpDocType, []Code{MismatchingDocblockPropertyType, IncompatiblePropertyType}},
	{idPropertyOnlyWritten, []Code{UnreadProperty}},
	{idPropertyUnused, []Code{UnreadProperty}},
	{idPropertyNeverRead, []Code{UnreadProperty}},
	{idPropertyOnlyRead, []Code{UnwrittenProperty}},
	{idPropertyNeverWritten, []Code{UnwrittenProperty}},
	{idGenericsNotGeneric, []Code{ExcessTypeArguments, ExcessAliasTypeArguments}},
	{idGenericsMoreTypes, []Code{ExcessTypeArguments, ExcessAliasTypeArguments}},
	{idOffsetNonArray, []Code{InvalidDestructuring}},
	{idOffsetAssignDim, []Code{InvalidOffsetWrite}},
	{idOffsetAssignValue, []Code{InvalidOffsetValue}},
	{idGenericsNotCompatible, []Code{InvalidAncestorType}},
	{idRegexpPattern, []Code{InvalidRegex}},
	{idStaticAsymmetricVisibility, []Code{StaticAsymmetricVisibility}},
	{idUnsetOffset, []Code{InvalidOffsetUnset}},
	{idForeachEmptyArray, []Code{EmptyIterator}},
	{idArrayUnpackNonIterable, []Code{InvalidArrayUnpacking}},
	{idArgumentUnpackNonIterable, []Code{InvalidArgumentUnpacking}},
	{idArgumentUnresolvableType, []Code{UnresolvableArgument}},
	{idAssignUnused, []Code{UnusedAssignment}},
	{idAssignOverwritten, []Code{OverwrittenAssignment}},
	{idPreIncType, []Code{InvalidStepOperand}},
	{idPostIncType, []Code{InvalidStepOperand}},
	{idPreDecType, []Code{InvalidStepOperand}},
	{idPostDecType, []Code{InvalidStepOperand}},
	{idMagicOutOfClass, []Code{EmptyMagicConstant}},
	{idMagicOutOfTrait, []Code{EmptyMagicConstant}},
	{idMagicOutOfFunction, []Code{EmptyMagicConstant}},
	{idMagicOutOfNamespace, []Code{EmptyMagicConstant}},
	{idBooleanAndResultUnused, []Code{UnusedExpression}},
	{idBooleanOrResultUnused, []Code{UnusedExpression}},
	{idLogicalAndResultUnused, []Code{UnusedExpression}},
	{idLogicalOrResultUnused, []Code{UnusedExpression}},
	{idLogicalXorResultUnused, []Code{UnusedExpression}},
	{idTernaryResultUnused, []Code{UnusedExpression}},
}

var identifierCodes = func() map[string]codeSet {
	m := make(map[string]codeSet, len(phpstanIdentifiers))
	for _, id := range phpstanIdentifiers {
		m[id.name] = m[id.name].union(codes(id.codes...))
	}
	return m
}()

func addIdentifier(id identifier) {
	phpstanIdentifiers = append(phpstanIdentifiers, id)
	identifierCodes[id.name] = identifierCodes[id.name].union(codes(id.codes...))
}

func PHPStanIdentifiers() iter.Seq2[string, []Code] { return identifiers(phpstanIdentifiers) }

func identifiers(list []identifier) iter.Seq2[string, []Code] {
	return func(yield func(string, []Code) bool) {
		for _, id := range list {
			if !yield(id.name, id.codes) {
				return
			}
		}
	}
}
