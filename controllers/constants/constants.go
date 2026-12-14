// Package constants ...
package constants

import (
	"fmt"
	"time"
)

const (
	APIGroup = "objectdriver.csi.ibm.com"

	APIVersion           = "v1"
	CSIOperatorName      = "ibm-object-csi-driver-operator"
	CSIOperatorNamespace = "ibm-object-csi-operator"
	CSIDriverName        = "ibm-object-csi-driver"
	DriverName           = "cos.s3.csi.ibm.io"
	DeploymentName       = "ibm-object-csi-operator-controller-manager"

	RbacAuthorizationAPIGroup = "rbac.authorization.k8s.io"
	SecurityOpenshiftAPIGroup = "security.openshift.io"
	StorageAPIGroup           = "storage.k8s.io"

	CSINodesResource                   = "csinodes"
	SecretsResource                    = "secrets"
	SecurityContextConstraintsResource = "securitycontextconstraints"
	StorageClassesResource             = "storageclasses"
	EventsResource                     = "events"
	NodesResource                      = "nodes"
	PersistentVolumesResource          = "persistentvolumes"
	PersistentVolumeClaimsResource     = "persistentvolumeclaims"
	ConfigMapResource                  = "configmaps"

	VerbGet    = "get"
	VerbList   = "list"
	VerbWatch  = "watch"
	VerbCreate = "create"
	VerbUpdate = "update"
	VerbPatch  = "patch"
	VerbDelete = "delete"

	CSINodeDriverRegistrar = "csi-node-driver-registrar"
	CSIProvisioner         = "csi-provisioner"
	LivenessProbe          = "livenessprobe"

	ControllerSocketVolumeMountPath                       = "/var/lib/csi/sockets/pluginproxy/"
	NodeSocketVolumeMountPath                             = "/csi"
	ControllerLivenessProbeContainerSocketVolumeMountPath = "/csi"
	ControllerSocketPath                                  = "/var/lib/csi/sockets/pluginproxy/csi.sock"
	NodeSocketPath                                        = "/csi/csi.sock"
	NodeRegistrarSocketPath                               = "/var/lib/kubelet/plugins/cos.s3.csi.ibm.io/csi.sock"
	COSCSIMounterSocketPath                               = "/var/lib/coscsi-sock/coscsi.sock"
	CSIEndpoint                                           = "unix:///var/lib/csi/sockets/pluginproxy/csi.sock"
	CSINodeEndpoint                                       = "unix:///csi/csi.sock"
	RegistrationVolumeMountPath                           = "/registration"

	NodeContainerName       = "ibm-object-csi-node"
	ControllerContainerName = "ibm-object-csi-controller"

	RegistrationVolumeName = "registration-dir"
	PluginVolumeName       = "plugin-dir"
	SocketVolumeName       = "socket-dir"

	HealthPortName                = "healthz"
	HealthPortNumber              = 9808
	CosCsiMounterHealthPortName   = "socket-health"
	CosCsiMounterHealthPortNumber = 9080

	CSIController                         = "controller"
	CSINode                               = "node"
	CSIControllerServiceAccount           = "controller-sa"
	CSINodeServiceAccount                 = "node-sa"
	ExternalProvisionerClusterRole        = "external-provisioner-clusterrole"
	ExternalProvisionerClusterRoleBinding = "external-provisioner-clusterrolebinding"
	CSIControllerSCCClusterRole           = "controller-scc-clusterrole"
	CSIControllerSCCClusterRoleBinding    = "controller-scc-clusterrolebinding"
	CSINodeSCCClusterRole                 = "node-scc-clusterrole"
	CSINodeSCCClusterRoleBinding          = "node-scc-clusterrolebinding"
	CSINodePriorityClassName              = "system-node-critical"
	CSIControllerPriorityClassName        = "ibm-app-cluster-critical"

	ParamsConfigMap          = "managed-addon-ibm-object-csi-driver"
	ParamsConfigMapNamespace = "kube-system"
	ObjectCSIDriver          = "ibm-object-csi"

	RetainPolicyTag = "retain"

	StorageClassPrefix = "ibm-object-storage"

	RcloneRetainStorageClass = StorageClassPrefix + "-rclone-retain"
	RcloneStorageClass       = StorageClassPrefix + "-rclone"
	S3fsRetainStorageClass   = StorageClassPrefix + "-s3fs-retain"
	S3fsStorageClass         = StorageClassPrefix + "-s3fs"

	MountS3RetainStorageClass = StorageClassPrefix + "-mount-s3-retain"
	MountS3StorageClass       = StorageClassPrefix + "-mount-s3"

	S3ProviderIBM    = "ibm-cos"
	S3ProviderAWS    = "aws"
	S3ProviderWasabi = "wasabi"
	IaasIBMClassic   = "ibm-classic"
	IaasIBMVPC       = "ibm-vpc"

	// Environment variable names injected into the controller and node containers.
	EnvIAMEndpoint               = "IAM_ENDPOINT"
	EnvCOSResourceConfigEndpoint = "COS_RESOURCE_CONFIG_ENDPOINT"

	// IAM and COS resource config endpoints per IaaS provider type.
	// Empty strings are used when the provider is unknown.
	IAMEndpointVPC     = "https://private.iam.cloud.ibm.com"
	IAMEndpointClassic = "https://iam.cloud.ibm.com"
	IAMEndpointUnknown = ""

	COSResourceConfigEndpointVPC     = "https://config.direct.cloud-object-storage.cloud.ibm.com/v1"
	COSResourceConfigEndpointClassic = "https://config.private.cloud-object-storage.cloud.ibm.com/v1"
	COSResourceConfigEndpointUnknown = ""

	IBMEP    = "https://s3.%s.%s.cloud-object-storage.appdomain.cloud"
	AWSEP    = "https://s3.%s.amazonaws.com"
	WasabiEP = "https://s3.%s.wasabisys.com"

	DefaultLogTailLines    = 300
	DefaultNamespace       = "default"
	ReconcilationTime      = 5 * time.Minute
	TransportEndpointError = "transport endpoint is not connected"

	InfraProviderPlatformIBM = "IBMCloud"
	InfraProviderType        = "VPC"

	MaxVolumesPerNodeEnv = "MAX_VOLUMES_PER_NODE"
	//ConfigMap keys
	MaxVolumesPerNodeCMKey            = "maxVolumesPerNode"
	NodeServerCPURequestCMKey         = "nodeServerCPURequest"
	NodeServerMemoryRequestCMKey      = "nodeServerMemoryRequest"
	NodeServerCPULimitCMKey           = "nodeServerCPULimit"
	NodeServerMemoryLimitCMKey        = "nodeServerMemoryLimit"
	RestrictNodeServerSchedulingCMKey = "restrictNodeServerScheduling"

	CSIAddonNodeLabelKey   = "cos.csi.ibm.io/csi-node"
	CSIAddonNodeLabelValue = "true"

	// AddonManagerModeLabel is the label set by the addon deployment.yaml. RBAC objects with an
	// empty value are not managed (or cleaned up) by the addon manager.
	AddonManagerModeLabel = "addonmanager.kubernetes.io/mode"

	KindClusterRole        = "ClusterRole"
	KindClusterRoleBinding = "ClusterRoleBinding"
	KindRole               = "Role"
	KindRoleBinding        = "RoleBinding"

	kubeSystemNamespace = "kube-system"
)

// RBACTarget identifies an RBAC object. Namespace is empty for cluster-scoped kinds.
type RBACTarget struct {
	Kind      string
	Name      string
	Namespace string
}

// NamespaceOwnedRBACObjects are the RBAC objects deployed with addonmanager.kubernetes.io/mode: "".
// The operator adds the operator namespace as their owner so that they are garbage collected
// when the namespace is deleted.
var NamespaceOwnedRBACObjects = []RBACTarget{
	{Kind: KindClusterRole, Name: "ibm-object-csi-operator-manager-role"},
	{Kind: KindClusterRoleBinding, Name: "ibm-object-csi-operator-manager-rolebinding"},
	{Kind: KindRole, Name: "leader-election-role", Namespace: CSIOperatorNamespace},
	{Kind: KindRoleBinding, Name: "leader-election-rolebinding", Namespace: CSIOperatorNamespace},
	{Kind: KindRole, Name: "ibm-object-csi-operator-role", Namespace: CSIOperatorNamespace},
	{Kind: KindRoleBinding, Name: "ibm-object-csi-operator-rolebinding", Namespace: CSIOperatorNamespace},
	{Kind: KindRole, Name: "ibm-object-csi-operator-kube-system-cm-role", Namespace: kubeSystemNamespace},
	{Kind: KindRoleBinding, Name: "ibm-object-csi-operator-kube-system-cm-rolebinding", Namespace: kubeSystemNamespace},
}

type FinalizerOps int

const (
	AddFinalizer FinalizerOps = iota + 1
	RemoveFinalizer
)

// RegionToGeography maps IBM Cloud regions to their geography (us/eu/ap) for cross-regional endpoints and locationConstraints
var RegionToGeography = map[string]string{
	"us-south": "us",
	"us-east":  "us",
	"br-sao":   "us",
	"ca-tor":   "us",
	"ca-mon":   "us",
	"eu-gb":    "eu",
	"eu-de":    "eu",
	"eu-es":    "eu",
	"eu-fr2":   "eu",
	"au-syd":   "ap",
	"jp-tok":   "ap",
	"jp-osa":   "ap",
	"in-che":   "ap",
	"in-mum":   "ap",
}

var CommonCSIResourceLabels = map[string]string{
	"app.kubernetes.io/part-of":    CSIDriverName,
	"app.kubernetes.io/managed-by": CSIOperatorName,
}

var CommonCSIResourceLabelForCaching = map[string]string{
	"app.kubernetes.io/part-of": CSIDriverName,
}

// GetResourceName returns the name of a resource for a CSI driver
func GetResourceName(name string) string {
	return fmt.Sprintf("%s-%s", ObjectCSIDriver, name)
}
