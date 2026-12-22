package analyzer

import "iter"

const (
	psalmUndefinedGlobalVariable              = "UndefinedGlobalVariable"
	psalmPossiblyUndefinedGlobalVariable      = "PossiblyUndefinedGlobalVariable"
	psalmUndefinedDocblockClass               = "UndefinedDocblockClass"
	psalmUndefinedTrait                       = "UndefinedTrait"
	psalmUndefinedInterfaceMethod             = "UndefinedInterfaceMethod"
	psalmUndefinedMagicMethod                 = "UndefinedMagicMethod"
	psalmPossiblyUndefinedMethod              = "PossiblyUndefinedMethod"
	psalmUndefinedPropertyAssignment          = "UndefinedPropertyAssignment"
	psalmUndefinedThisPropertyFetch           = "UndefinedThisPropertyFetch"
	psalmUndefinedThisPropertyAssignment      = "UndefinedThisPropertyAssignment"
	psalmUndefinedMagicPropertyFetch          = "UndefinedMagicPropertyFetch"
	psalmUndefinedMagicPropertyAssignment     = "UndefinedMagicPropertyAssignment"
	psalmNoInterfaceProperties                = "NoInterfaceProperties"
	psalmInvalidScalarArgument                = "InvalidScalarArgument"
	psalmNullArgument                         = "NullArgument"
	psalmPossiblyNullArgument                 = "PossiblyNullArgument"
	psalmPossiblyFalseArgument                = "PossiblyFalseArgument"
	psalmArgumentTypeCoercion                 = "ArgumentTypeCoercion"
	psalmMixedArgument                        = "MixedArgument"
	psalmMixedArgumentTypeCoercion            = "MixedArgumentTypeCoercion"
	psalmNullableReturnStatement              = "NullableReturnStatement"
	psalmFalsableReturnStatement              = "FalsableReturnStatement"
	psalmLessSpecificReturnStatement          = "LessSpecificReturnStatement"
	psalmMixedReturnStatement                 = "MixedReturnStatement"
	psalmMixedReturnTypeCoercion              = "MixedReturnTypeCoercion"
	psalmPossiblyInvalidMethodCall            = "PossiblyInvalidMethodCall"
	psalmMixedMethodCall                      = "MixedMethodCall"
	psalmPossiblyInvalidPropertyFetch         = "PossiblyInvalidPropertyFetch"
	psalmMixedPropertyFetch                   = "MixedPropertyFetch"
	psalmMixedPropertyAssignment              = "MixedPropertyAssignment"
	psalmMissingDocblockType                  = "MissingDocblockType"
	psalmRedundantConditionGivenDocblockType  = "RedundantConditionGivenDocblockType"
	psalmDocblockTypeContradiction            = "DocblockTypeContradiction"
	psalmParadoxicalCondition                 = "ParadoxicalCondition"
	psalmNonStaticSelfCall                    = "NonStaticSelfCall"
	psalmPossiblyNullPropertyAssignmentValue  = "PossiblyNullPropertyAssignmentValue"
	psalmPossiblyFalsePropertyAssignmentValue = "PossiblyFalsePropertyAssignmentValue"
	psalmPropertyTypeCoercion                 = "PropertyTypeCoercion"
	psalmMixedPropertyTypeCoercion            = "MixedPropertyTypeCoercion"
	psalmUnimplementedInterfaceMethod         = "UnimplementedInterfaceMethod"
	psalmMoreSpecificImplementedParamType     = "MoreSpecificImplementedParamType"
	psalmImplementedParamTypeMismatch         = "ImplementedParamTypeMismatch"
	psalmLessSpecificImplementedReturnType    = "LessSpecificImplementedReturnType"
	psalmPossiblyUndefinedIntArrayOffset      = "PossiblyUndefinedIntArrayOffset"
	psalmPossiblyUndefinedStringArrayOffset   = "PossiblyUndefinedStringArrayOffset"
	psalmUnusedMethodCall                     = "UnusedMethodCall"
	psalmImpureMethodCall                     = "ImpureMethodCall"
	psalmImpureStaticVariable                 = "ImpureStaticVariable"
	psalmImpureGlobalVariable                 = "ImpureGlobalVariable"
	psalmImpureByReferenceAssignment          = "ImpureByReferenceAssignment"
	psalmPossiblyInvalidArrayAccess           = "PossiblyInvalidArrayAccess"
	psalmNullArrayAccess                      = "NullArrayAccess"
	psalmPossiblyNullArrayAccess              = "PossiblyNullArrayAccess"
	psalmMixedArrayAccess                     = "MixedArrayAccess"
	psalmInvalidArrayAssignment               = "InvalidArrayAssignment"
	psalmPossiblyInvalidArrayAssignment       = "PossiblyInvalidArrayAssignment"
	psalmMixedArrayAssignment                 = "MixedArrayAssignment"
	psalmPossiblyInvalidOperand               = "PossiblyInvalidOperand"
	psalmPossiblyNullOperand                  = "PossiblyNullOperand"
	psalmPossiblyFalseOperand                 = "PossiblyFalseOperand"
	psalmMixedOperand                         = "MixedOperand"
	psalmNullIterator                         = "NullIterator"
	psalmPossiblyNullIterator                 = "PossiblyNullIterator"
	psalmPossiblyFalseIterator                = "PossiblyFalseIterator"
	psalmPossiblyNullFunctionCall             = "PossiblyNullFunctionCall"
	psalmMixedFunctionCall                    = "MixedFunctionCall"
	psalmRedundantNullsafeOperator            = "RedundantNullsafeOperator"
	psalmUndefinedInterface                   = "UndefinedInterface"
	psalmInvalidInterfaceImplementation       = "InvalidInterfaceImplementation"
	psalmDuplicateConstant                    = "DuplicateConstant"
	psalmDuplicateProperty                    = "DuplicateProperty"
	psalmDuplicateParam                       = "DuplicateParam"
	psalmDuplicateEnumCase                    = "DuplicateEnumCase"
	psalmMethodSignatureMustOmitReturnType    = "MethodSignatureMustOmitReturnType"
	psalmOverriddenPropertyAccess             = "OverriddenPropertyAccess"
	psalmOverriddenFinalProperty              = "OverriddenFinalProperty"
	psalmNonInvariantDocblockPropertyType     = "NonInvariantDocblockPropertyType"
	psalmOverriddenFinalConstant              = "OverriddenFinalConstant"
	psalmUndefinedAttributeClass              = "UndefinedAttributeClass"
	psalmParentNotFound                       = "ParentNotFound"
	psalmStringIncrement                      = "StringIncrement"
	psalmExtensionRequirementViolation        = "ExtensionRequirementViolation"
	psalmImplementationRequirementViolation   = "ImplementationRequirementViolation"
	psalmInheritorViolation                   = "InheritorViolation"
	psalmTooManyTemplateParams                = "TooManyTemplateParams"
	psalmEmptyArrayAccess                     = "EmptyArrayAccess"
	psalmNullArrayOffset                      = "NullArrayOffset"
	psalmDeprecatedClass                      = "DeprecatedClass"
	psalmDeprecatedFunction                   = "DeprecatedFunction"
	psalmDeprecatedProperty                   = "DeprecatedProperty"
	psalmDeprecatedConstant                   = "DeprecatedConstant"
	psalmRawObjectIteration                   = "RawObjectIteration"
	psalmPossibleRawObjectIteration           = "PossibleRawObjectIteration"
	psalmMixedClone                           = "MixedClone"
	psalmPossiblyInvalidClone                 = "PossiblyInvalidClone"
	psalmNullFunctionCall                     = "NullFunctionCall"
	psalmInternalClass                        = "InternalClass"
	psalmInternalFunction                     = "InternalFunction"
	psalmInternalProperty                     = "InternalProperty"
)

var (
	psalmArgument         = []Code{InvalidArgument, PossiblyInvalidArgument}
	psalmReturnStatement  = []Code{InvalidReturnStatement, PossiblyInvalidReturnStatement}
	psalmMethodCall       = []Code{NullMethodCall, PossiblyNullMethodCall, InvalidMethodCall, PossiblyInvalidMethodCall}
	psalmPropertyAccess   = []Code{NullPropertyAccess, PossiblyNullPropertyAccess, InvalidPropertyAccess, PossiblyInvalidPropertyAccess}
	psalmAlwaysOrNever    = []Code{RedundantCondition, ImpossibleCondition}
	psalmPropertyValue    = []Code{InvalidPropertyAssignmentValue, PossiblyInvalidPropertyAssignmentValue}
	psalmUndefinedIndex   = []Code{UndefinedArrayIndex, PossiblyUndefinedArrayIndex}
	psalmArrayOffset      = []Code{InvalidArrayOffset, PossiblyInvalidArrayOffset}
	psalmIterator         = []Code{InvalidIterator, PossiblyInvalidIterator}
	psalmFunctionCall     = []Code{InvalidFunctionCall, PossiblyInvalidFunctionCall}
	psalmSignatureParam   = []Code{IncompatibleParameterType}
	psalmSignatureReturn  = []Code{IncompatibleReturnType}
	psalmNonExistentProp  = []Code{NonExistentProperty}
	psalmNonExistentMeth  = []Code{NonExistentMethod}
	psalmNonExistentClass = []Code{NonExistentClass}
)

var psalmIssueTypes = []identifier{
	{psalmUndefinedVariable, undefinedVariable},
	{psalmUndefinedGlobalVariable, undefinedVariable},
	{psalmPossiblyUndefinedVariable, undefinedVariable},
	{psalmPossiblyUndefinedGlobalVariable, undefinedVariable},
	{psalmUndefinedClass, append([]Code{EnumInstantiation, InvalidAncestorKind, InvalidTraitUse}, psalmNonExistentClass...)},
	{psalmUndefinedDocblockClass, psalmNonExistentClass},
	{psalmUndefinedAttributeClass, psalmNonExistentClass},
	{psalmUndefinedTrait, append([]Code{InvalidAncestorKind}, psalmNonExistentClass...)},
	{psalmUndefinedFunction, []Code{NonExistentFunction}},
	{psalmUndefinedMethod, psalmNonExistentMeth},
	{psalmUndefinedInterfaceMethod, psalmNonExistentMeth},
	{psalmUndefinedMagicMethod, psalmNonExistentMeth},
	{psalmPossiblyUndefinedMethod, psalmNonExistentMeth},
	{psalmUndefinedPropertyFetch, psalmNonExistentProp},
	{psalmUndefinedPropertyAssignment, psalmNonExistentProp},
	{psalmUndefinedThisPropertyFetch, psalmNonExistentProp},
	{psalmUndefinedThisPropertyAssignment, psalmNonExistentProp},
	{psalmUndefinedMagicPropertyFetch, psalmNonExistentProp},
	{psalmUndefinedMagicPropertyAssignment, psalmNonExistentProp},
	{psalmNoInterfaceProperties, psalmNonExistentProp},
	{psalmUndefinedConstant, []Code{NonExistentConstant, NonExistentClassConstant}},
	{psalmTooFewArguments, []Code{TooFewArguments, MissingArgument, MismatchedPlaceholders}},
	{psalmTooManyArguments, []Code{TooManyArguments, IgnoredArgument, MismatchedPlaceholders}},
	{psalmInvalidArgument, psalmArgument},
	{psalmInvalidScalarArgument, psalmArgument},
	{psalmNullArgument, psalmArgument},
	{psalmPossiblyInvalidArgument, psalmArgument},
	{psalmPossiblyNullArgument, psalmArgument},
	{psalmPossiblyFalseArgument, psalmArgument},
	{psalmArgumentTypeCoercion, psalmArgument},
	{psalmMixedArgument, psalmArgument},
	{psalmMixedArgumentTypeCoercion, psalmArgument},
	{psalmInvalidReturnStatement, append([]Code{VoidResultUsed}, psalmReturnStatement...)},
	{psalmNullableReturnStatement, psalmReturnStatement},
	{psalmFalsableReturnStatement, psalmReturnStatement},
	{psalmLessSpecificReturnStatement, psalmReturnStatement},
	{psalmMixedReturnStatement, psalmReturnStatement},
	{psalmMixedReturnTypeCoercion, psalmReturnStatement},
	{psalmNullReference, psalmMethodCall},
	{psalmPossiblyNullReference, psalmMethodCall},
	{psalmInvalidMethodCall, psalmMethodCall},
	{psalmPossiblyInvalidMethodCall, psalmMethodCall},
	{psalmMixedMethodCall, []Code{MixedMethodCall}},
	{psalmNullPropertyFetch, psalmPropertyAccess},
	{psalmPossiblyNullPropertyFetch, psalmPropertyAccess},
	{psalmInvalidPropertyFetch, append([]Code{UnreadableProperty}, psalmPropertyAccess...)},
	{psalmPossiblyInvalidPropertyFetch, psalmPropertyAccess},
	{psalmMixedPropertyFetch, []Code{MixedPropertyAccess}},
	{psalmMixedPropertyAssignment, []Code{MixedPropertyAccess}},
	{psalmInvalidDocblock, invalidDocblock},
	{psalmMissingDocblockType, invalidDocblock},
	{psalmUnusedPsalmSuppress, []Code{UnusedPragma}},
	{psalmUnreachableCode, []Code{UnreachableCode}},
	{psalmRedundantCondition, []Code{RedundantCondition}},
	{psalmRedundantConditionGivenDocblockType, []Code{RedundantCondition}},
	{psalmImpossibleCondition, []Code{ImpossibleCondition}},
	{psalmNonNullableCoalesce, []Code{ImpossibleCondition}},
	{psalmDocblockTypeContradiction, psalmAlwaysOrNever},
	{psalmParadoxicalCondition, psalmAlwaysOrNever},
	{psalmMatchNotExhaustive, []Code{MatchNotExhaustive}},
	{psalmInaccessibleMethod, []Code{InaccessibleMethod}},
	{psalmInaccessibleProperty, []Code{InaccessibleProperty, ReadonlyPropertyWrite, ReadonlyDocWrite, InvalidUnset}},
	{psalmInaccessibleClassConstant, []Code{InaccessibleClassConstant}},
	{psalmNonStaticSelfCall, []Code{StaticCallToInstanceMethod, OutsideClassScope}},
	{psalmStaticCallToInstanceMethod, []Code{StaticCallToInstanceMethod}},
	{psalmInvalidPropertyAssignmentValue, append([]Code{InvalidSetHookParameter}, psalmPropertyValue...)},
	{psalmPossiblyInvalidPropertyAssignmentValue, psalmPropertyValue},
	{psalmPossiblyNullPropertyAssignmentValue, psalmPropertyValue},
	{psalmPossiblyFalsePropertyAssignmentValue, psalmPropertyValue},
	{psalmPropertyTypeCoercion, psalmPropertyValue},
	{psalmMixedPropertyTypeCoercion, psalmPropertyValue},
	{psalmAbstractInstantiation, []Code{AbstractInstantiation}},
	{psalmInterfaceInstantiation, []Code{InterfaceInstantiation}},
	{psalmUnimplementedAbstractMethod, []Code{UnimplementedAbstractMethod}},
	{psalmUnimplementedInterfaceMethod, []Code{UnimplementedAbstractMethod}},
	{psalmMoreSpecificImplementedParamType, psalmSignatureParam},
	{psalmImplementedParamTypeMismatch, psalmSignatureParam},
	{psalmIncompatibleReturnType, psalmSignatureReturn},
	{psalmLessSpecificImplementedReturnType, psalmSignatureReturn},
	{psalmIncompatibleParameterType, []Code{IncompatibleParameterType, IncompatibleReturnType, OverrideFinalMethod}},
	{psalmExtendFinalClass, []Code{ExtendFinalClass, InvalidAncestorKind, ReadonlyMismatch}},
	{psalmInvalidOverrideAttribute, []Code{InvalidOverrideAttribute}},
	{psalmInvalidNamedArgument, []Code{InvalidNamedArgument, DuplicateArgument}},
	{psalmPossiblyUndefinedArrayIndex, psalmUndefinedIndex},
	{psalmPossiblyUndefinedIntArrayOffset, psalmUndefinedIndex},
	{psalmPossiblyUndefinedStringArrayOffset, psalmUndefinedIndex},
	{psalmInvalidArrayOffset, append([]Code{UndefinedArrayIndex}, psalmArrayOffset...)},
	{psalmPossiblyInvalidArrayOffset, psalmArrayOffset},
	{psalmMixedArrayOffset, []Code{MixedArrayOffset}},
	{psalmInvalidArrayAccess, []Code{InvalidArrayAccess}},
	{psalmPossiblyInvalidArrayAccess, []Code{InvalidArrayAccess}},
	{psalmNullArrayAccess, []Code{InvalidArrayAccess}},
	{psalmPossiblyNullArrayAccess, []Code{InvalidArrayAccess}},
	{psalmMixedArrayAccess, []Code{MixedArrayAccess}},
	{psalmInvalidArrayAssignment, []Code{InvalidArrayAccess}},
	{psalmPossiblyInvalidArrayAssignment, []Code{InvalidArrayAccess}},
	{psalmMixedArrayAssignment, []Code{InvalidArrayAccess, MixedArrayAccess}},
	{psalmInvalidOperand, []Code{InvalidOperand}},
	{psalmPossiblyInvalidOperand, []Code{InvalidOperand}},
	{psalmPossiblyNullOperand, []Code{InvalidOperand}},
	{psalmPossiblyFalseOperand, []Code{InvalidOperand}},
	{psalmMixedOperand, []Code{InvalidOperand}},
	{psalmMismatchingDocblockParamType, []Code{MismatchingDocblockParamType}},
	{psalmMismatchingDocblockReturnType, []Code{MismatchingDocblockReturnType}},
	{psalmInvalidEnumCaseValue, []Code{InvalidEnumCaseValue}},
	{psalmMissingTemplateParameter, []Code{MissingTemplateParameter}},
	{psalmMissingParameterType, []Code{MissingParameterType}},
	{psalmMissingClosureParameterType, []Code{MissingClosureParameterType}},
	{psalmMissingReturnType, []Code{MissingReturnType}},
	{psalmMissingClosureReturnType, []Code{MissingClosureReturnType}},
	{psalmMissingPropertyType, []Code{MissingPropertyType}},
	{psalmUnsafeNewStatic, []Code{UnsafeNewStatic}},
	{psalmTemplateVarianceViolation, []Code{TemplateArgumentOutOfBound}},
	{psalmVoidResultUsed, []Code{VoidResultUsed, VoidExpressionUsed}},
	{psalmInvalidIterator, psalmIterator},
	{psalmNullIterator, psalmIterator},
	{psalmPossiblyInvalidIterator, psalmIterator},
	{psalmPossiblyNullIterator, psalmIterator},
	{psalmPossiblyFalseIterator, psalmIterator},
	{psalmInvalidFunctionCall, psalmFunctionCall},
	{psalmPossiblyInvalidFunctionCall, psalmFunctionCall},
	{psalmPossiblyNullFunctionCall, psalmFunctionCall},
	{psalmMixedFunctionCall, psalmFunctionCall},
	{psalmInvalidThrow, []Code{InvalidThrow, PossiblyInvalidThrow}},
	{psalmInvalidParamDefault, []Code{InvalidParamDefault}},
	{psalmRedundantNullsafeOperator, []Code{UnnecessaryNullsafe}},
	{psalmStaticAsymmetricVisibility, []Code{StaticAsymmetricVisibility}},
	{psalmUnresolvableArgument, []Code{UnresolvableArgument}},
	{psalmInvalidEnumMethod, []Code{InvalidEnumMember}},
	{psalmDuplicateEnumCaseValue, []Code{DuplicateEnumValue}},
	{psalmDuplicateMethod, []Code{DuplicateMember}},
	{psalmNonInvariantPropertyType, []Code{IncompatiblePropertyOverride}},
	{psalmLessSpecificClassConstantType, []Code{IncompatibleConstantOverride, IncompatibleConstantType}},
	{psalmInvalidConstantAssignmentValue, []Code{InvalidConstantValue, MismatchingDocblockConstantType}},
	{psalmInvalidPropertyAssignment, []Code{UnwritableProperty}},
	{psalmConstantDeclarationInTrait, []Code{TraitConstantAccess}},
	{psalmInvalidClassConstantType, []Code{InvalidConstantName, IncompatibleConstantType}},
	{psalmInvalidNoDiscard, []Code{InvalidAttributeTarget, RepeatedAttribute, NotAnAttribute, InvalidNoDiscard}},
	{psalmNamedArgumentNotAllowed, []Code{DisallowedNamedArgument}},
	{psalmDeprecatedSyntax, []Code{RequiredAfterOptional, DeprecatedSyntax}},
	{psalmDeprecatedInterface, []Code{MissingMagicSerialization}},
	{psalmMethodSignatureMustProvideReturnType, []Code{IncompatibleTentativeReturn}},
	{psalmPrivateFinalMethod, []Code{FinalPrivateMethod}},
	{psalmInvalidClone, []Code{InvalidClone}},
	{psalmInvalidPassByReference, []Code{PipedReference, InvalidPassByReference}},
	{psalmReservedWord, []Code{UnresolvableNativeType}},
	{psalmUndefinedInterface, []Code{InvalidAncestorKind}},
	{psalmInvalidInterfaceImplementation, []Code{InvalidAncestorKind}},
	{psalmDuplicateConstant, []Code{DuplicateMember, DuplicateDeclaration}},
	{psalmDuplicateProperty, []Code{DuplicateMember, DuplicateDeclaration}},
	{psalmDuplicateParam, []Code{DuplicateMember, DuplicateDeclaration}},
	{psalmDuplicateEnumCase, []Code{DuplicateMember, DuplicateDeclaration}},
	{psalmMethodSignatureMustOmitReturnType, []Code{InvalidConstructorDeclaration}},
	{psalmOverriddenPropertyAccess, []Code{IncompatiblePropertyOverride}},
	{psalmOverriddenFinalProperty, []Code{IncompatiblePropertyOverride}},
	{psalmNonInvariantDocblockPropertyType, []Code{IncompatiblePropertyOverride}},
	{psalmOverriddenFinalConstant, []Code{IncompatibleConstantOverride}},
	{psalmParentNotFound, []Code{OutsideClassScope}},
	{psalmStringIncrement, []Code{InvalidOperand, NonNumericOperand}},
	{psalmIncorrectNameCase, []Code{IncorrectNameCase}},
	{psalmIncorrectClassCase, []Code{IncorrectClassCase}},
	{psalmInvalidDeclare, []Code{InvalidDeclare}},
	{psalmLooseComparison, []Code{LooseComparison}},
	{psalmLooseFunctionCall, []Code{LooseFunctionCall}},
	{psalmDuplicateDeclaration, []Code{DuplicateMember, DuplicateDeclaration}},
	{psalmInvalidJump, []Code{InvalidJump}},
	{psalmInvalidCatch, []Code{InvalidCatch}},
	{psalmExplicitConstructorCall, []Code{ExplicitConstructorCall}},
	{psalmUselessCast, []Code{UselessCast}},
	{psalmDisallowedConstruct, []Code{DisallowedConstruct}},
	{psalmDuplicateArrayKey, []Code{DuplicateArrayKey}},
	{psalmUnusedMethod, []Code{UnusedMethod}},
	{psalmRedundantFunctionCall, []Code{RedundantFunctionCall}},
	{psalmInvalidDocblockTag, []Code{InvalidDocblockTag}},
	{psalmLessVisibleOverride, []Code{LessVisibleOverride}},
	{psalmInvalidVariableName, []Code{InvalidVariableName}},
	{psalmExtensionRequirementViolation, []Code{MissingRequiredAncestor}},
	{psalmImplementationRequirementViolation, []Code{MissingRequiredAncestor}},
	{psalmInheritorViolation, []Code{DisallowedSubtype}},
	{psalmTooManyTemplateParams, []Code{ExcessTypeArguments}},
	{psalmEmptyArrayAccess, []Code{UndefinedArrayIndex}},
	{psalmNullArrayOffset, []Code{UndefinedArrayIndex}},
	{psalmDeprecatedClass, []Code{DeprecatedUsage}},
	{psalmDeprecatedFunction, []Code{DeprecatedUsage}},
	{psalmDeprecatedProperty, []Code{DeprecatedUsage}},
	{psalmDeprecatedConstant, []Code{DeprecatedUsage}},
	{psalmRawObjectIteration, []Code{InvalidIterator}},
	{psalmPossibleRawObjectIteration, []Code{PossiblyInvalidIterator}},
	{psalmMixedClone, []Code{InvalidClone}},
	{psalmPossiblyInvalidClone, []Code{InvalidClone}},
	{psalmNullFunctionCall, []Code{InvalidFunctionCall}},
	{psalmInternalClass, []Code{InternalUsage}},
	{psalmInternalFunction, []Code{InternalUsage}},
	{psalmInternalProperty, []Code{InternalUsage}},
	{psalmImpureFunctionCall, []Code{ImpureFunctionCall, ImpureOutput, ImpureExecution, ImpureGenerator}},
	{psalmUnusedMethodCall, []Code{UnusedPureResult}},
	{psalmUnusedPureResult, []Code{UnusedPureResult}},
	{psalmImpureMethodCall, []Code{ImpureFunctionCall}},
	{psalmImpureStaticVariable, []Code{ImpureStateAccess}},
	{psalmImpureStateAccess, []Code{ImpureStateAccess}},
	{psalmImpureGlobalVariable, []Code{ImpureStateAccess}},
	{psalmImpurePropertyWrite, []Code{ImpurePropertyWrite}},
	{psalmImpureByReferenceAssignment, []Code{ImpurePropertyWrite}},
	{psalmRiskyTruthyFalsyComparison, []Code{RiskyTruthyFalsyComparison}},
	{psalmParameterNameMismatch, []Code{ParameterNameMismatch}},
}

func PsalmIssueTypes() iter.Seq2[string, []Code] { return identifiers(psalmIssueTypes) }
