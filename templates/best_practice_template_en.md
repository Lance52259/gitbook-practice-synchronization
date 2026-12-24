# Deploy {Scene}

(H1 must start with `Deploy`. Correct: `# Deploy Black/White Lists`. Wrong: `# AAD Black/White Lists`.)

## Application Scenario

{Describe the scenario in 2 to 4 sentences using Huawei Cloud product context and this practice goal. The second paragraph should start with `This best practice will introduce how to use Terraform…`. Do not keep meta-comment parentheses.}

## Related Resources/Data Sources

(H2 is fixed as `Related Resources/Data Sources`. Do not rename it to `Related Resources`, `Related Data Sources`, or `Related Resources and Data Sources`. Choose one of three lead-ins from the source: when both resources and data sources exist, use `This best practice involves the following main resources and data sources:`; when there is no data source, use `This best practice involves the following main resources:` and delete the `### Data Sources` section; when there are only data sources and no resources, use `This best practice involves the following main data sources:` and delete the `### Resources` section. Do not shorten the lead-in to `main data source`.)

This best practice involves the following main resources and data sources:

### Data Sources

- [{Description} (data.huaweicloud_xxx)](https://registry.terraform.io/providers/huaweicloud/huaweicloud/latest/docs/data-sources/xxx)
(Data source display names must include the `data.` prefix.)

### Resources

- [{Description} (huaweicloud_xxx)](https://registry.terraform.io/providers/huaweicloud/huaweicloud/latest/docs/resources/xxx)

### Resource/Data Source Dependencies

```
data.huaweicloud_xxx
    └── huaweicloud_xxx
```

## Operation Steps

### 1. Script Preparation

Prepare the TF file (e.g., main.tf) in the specified workspace for writing the current best practice script, ensuring that it (or other TF files in the same directory) contains the provider version declaration and Huawei Cloud authentication information required for deploying resources.
Refer to the [Preparation Before Deploying Huawei Cloud Resources](../../introductions/prepare_before_deploy.md) document for configuration introduction.
(Service-level practices use `../../introductions/prepare_before_deploy.md`; nested practices such as `dms/kafka/` or `workspace/desktop/` use `../../../introductions/prepare_before_deploy.md`.)

### 2. {Describe the first data source or resource in script order}

Add the following script to the TF file (e.g., main.tf):

```hcl
# If region is omitted, every such block must use the full inheritance sentence: in the specified region (if the region parameter is omitted, it inherits the region specified in the current provider block). Do not copy live `defaults to` / `defaults to inheriting` / `inherits the region from` comments.
# Declare a variable only when it is first introduced in this step; if a previous step already declared the same name, do not paste the variable block again and only reference var.xxx
variable "example_name" {
  description = "…"
  type        = string
}

resource "huaweicloud_xxx" "test" {
  name = var.example_name
}
```

**Parameter Description**:
- **name**: Assigned by referencing the input variable example_name

### n. Preset Input Parameters Required for Resource Deployment (Optional)

(`Required` and `(Optional)` are both mandatory in this title.)

In this practice, some resources and data sources use input variables for assignment, and these input parameters need to be entered manually during later deployment.
Terraform also supports presetting these configurations through a `tfvars` file, which avoids repeated input on each run.

Create a `terraform.tfvars` file in the working directory. Example content:

```hcl
# Fill in values from script variables; use placeholders for sensitive information
vpc_name = "example-vpc"
```

**Usage**:

1. Save the content above as `terraform.tfvars` in the working directory (this file name lets Terraform automatically import the `tfvars` file; other names need `.auto` before `tfvars`, such as `variables.auto.tfvars`)
2. Modify parameter values as needed
3. When you run `terraform plan` or `terraform apply`, Terraform automatically reads the variable values from this file

In addition to `terraform.tfvars`, you can also set variable values in these ways:

1. Command-line arguments: `terraform apply -var="vpc_name=my-vpc" -var="subnet_name=my-subnet"`
2. Environment variables: `export TF_VAR_vpc_name=my-vpc`
3. A custom-named variable file: `terraform apply -var-file="custom.tfvars"`

> Note: If the same variable is set in multiple ways, Terraform uses this priority: command-line arguments > variable files > environment variables > default values.

### x. Initialize and Apply Terraform Configuration

After the script configuration is complete, perform the following steps to create resources:

1. Run `terraform init` to initialize the environment
2. Run `terraform plan` to view the resource creation plan
3. After confirming the resource plan is correct, run `terraform apply` to start creating {main object of this practice}
4. Run `terraform show` to view the created {main object of this practice}

## Reference Information

- [Huawei Cloud {Product} Product Documentation](https://support.huaweicloud.com/{product}/index.html)
- [Huawei Cloud Provider Documentation](https://registry.terraform.io/providers/huaweicloud/huaweicloud/latest/docs)
- [Best Practice Source Code Reference For {ServiceName} {PracticeObject}](https://github.com/{B_REPO}/tree/{B_DEFAULT_BRANCH}/examples/{b_service}/{b_practice})

(The source-code anchor must be `Best Practice Source Code Reference For {ServiceName} {PracticeObject}`, for example `Best Practice Source Code Reference For AAD Black/White Lists`. Include the service name and do **not** include `Deploy`.)
