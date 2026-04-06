use flatten_otel::{
    flatten_metrics_request, json_from_instrumentation_scope, json_from_key_value_list,
    json_from_resource,
};
use opentelemetry_proto::tonic::{
    collector::metrics::v1::ExportMetricsServiceRequest,
    common::v1::{
        any_value::Value as AnyValueValue, AnyValue, InstrumentationScope, KeyValue,
    },
    metrics::v1::{
        metric::Data, number_data_point::Value as NumberValue, AggregationTemporality, Gauge,
        Metric, NumberDataPoint, ResourceMetrics, ScopeMetrics, Sum,
    },
    resource::v1::Resource,
};
use serde_json::{Map as JsonMap, Value as JsonValue};

// ---------------------------------------------------------------------------
// json_from_key_value_list
// ---------------------------------------------------------------------------

#[test]
fn test_json_from_key_value_list_empty() {
    let result = json_from_key_value_list(&vec![]);
    assert!(result.is_empty());
}

#[test]
fn test_json_from_key_value_list_string_value() {
    let kvl = vec![KeyValue {
        key: "service.name".to_string(),
        value: Some(AnyValue {
            value: Some(AnyValueValue::StringValue("myservice".to_string())),
        }),
    }];

    let result = json_from_key_value_list(&kvl);
    assert_eq!(result.get("service.name"), Some(&JsonValue::String("myservice".to_string())));
}

#[test]
fn test_json_from_key_value_list_multiple_types() {
    let kvl = vec![
        KeyValue {
            key: "count".to_string(),
            value: Some(AnyValue {
                value: Some(AnyValueValue::IntValue(42)),
            }),
        },
        KeyValue {
            key: "enabled".to_string(),
            value: Some(AnyValue {
                value: Some(AnyValueValue::BoolValue(true)),
            }),
        },
    ];

    let result = json_from_key_value_list(&kvl);
    assert!(result.contains_key("count"));
    assert_eq!(result.get("enabled"), Some(&JsonValue::Bool(true)));
}

// ---------------------------------------------------------------------------
// json_from_resource
// ---------------------------------------------------------------------------

#[test]
fn test_json_from_resource_empty_attributes() {
    let mut jm: JsonMap<String, JsonValue> = JsonMap::new();
    let resource = Resource {
        attributes: vec![],
        dropped_attributes_count: 0,
    };
    json_from_resource(&mut jm, &resource);
    assert!(jm.is_empty());
}

#[test]
fn test_json_from_resource_prefixes_attributes() {
    let mut jm: JsonMap<String, JsonValue> = JsonMap::new();
    let resource = Resource {
        attributes: vec![KeyValue {
            key: "host.name".to_string(),
            value: Some(AnyValue {
                value: Some(AnyValueValue::StringValue("myhost".to_string())),
            }),
        }],
        dropped_attributes_count: 0,
    };
    json_from_resource(&mut jm, &resource);
    assert_eq!(
        jm.get("resource.attributes.host.name"),
        Some(&JsonValue::String("myhost".to_string()))
    );
}

// ---------------------------------------------------------------------------
// json_from_instrumentation_scope
// ---------------------------------------------------------------------------

#[test]
fn test_json_from_instrumentation_scope_name_and_version() {
    let mut jm: JsonMap<String, JsonValue> = JsonMap::new();
    let scope = InstrumentationScope {
        name: "mylib".to_string(),
        version: "1.2.3".to_string(),
        attributes: vec![],
        dropped_attributes_count: 0,
    };
    json_from_instrumentation_scope(&mut jm, &scope);
    assert_eq!(jm.get("scope.name"), Some(&JsonValue::String("mylib".to_string())));
    assert_eq!(jm.get("scope.version"), Some(&JsonValue::String("1.2.3".to_string())));
}

#[test]
fn test_json_from_instrumentation_scope_empty_fields_not_inserted() {
    let mut jm: JsonMap<String, JsonValue> = JsonMap::new();
    let scope = InstrumentationScope {
        name: "".to_string(),
        version: "".to_string(),
        attributes: vec![],
        dropped_attributes_count: 0,
    };
    json_from_instrumentation_scope(&mut jm, &scope);
    assert!(!jm.contains_key("scope.name"));
    assert!(!jm.contains_key("scope.version"));
}

// ---------------------------------------------------------------------------
// flatten_metrics_request
// ---------------------------------------------------------------------------

#[test]
fn test_flatten_metrics_request_empty() {
    let req = ExportMetricsServiceRequest {
        resource_metrics: vec![],
    };
    let result = flatten_metrics_request(&req);
    assert!(result.is_empty());
}

#[test]
fn test_flatten_metrics_request_gauge_with_value() {
    let req = ExportMetricsServiceRequest {
        resource_metrics: vec![ResourceMetrics {
            resource: None,
            scope_metrics: vec![ScopeMetrics {
                scope: None,
                metrics: vec![Metric {
                    name: "http.requests".to_string(),
                    description: "Total HTTP requests".to_string(),
                    unit: "1".to_string(),
                    data: Some(Data::Gauge(Gauge {
                        data_points: vec![NumberDataPoint {
                            value: Some(NumberValue::AsDouble(42.0)),
                            time_unix_nano: 1_000_000_000,
                            start_time_unix_nano: 0,
                            attributes: vec![],
                            exemplars: vec![],
                            flags: 0,
                        }],
                    })),
                    metadata: vec![],
                }],
                schema_url: String::new(),
            }],
            schema_url: String::new(),
        }],
    };

    let result = flatten_metrics_request(&req);
    assert_eq!(result.len(), 1);

    let map = &result[0];
    assert_eq!(map.get("metric.name"), Some(&JsonValue::String("http.requests".to_string())));
    assert_eq!(map.get("metric.type"), Some(&JsonValue::String("gauge".to_string())));
    assert!(map.contains_key("metric.value"));
}

#[test]
fn test_flatten_metrics_request_sum_cumulative() {
    let req = ExportMetricsServiceRequest {
        resource_metrics: vec![ResourceMetrics {
            resource: None,
            scope_metrics: vec![ScopeMetrics {
                scope: None,
                metrics: vec![Metric {
                    name: "bytes.sent".to_string(),
                    description: String::new(),
                    unit: "By".to_string(),
                    data: Some(Data::Sum(Sum {
                        data_points: vec![NumberDataPoint {
                            value: Some(NumberValue::AsInt(1024)),
                            time_unix_nano: 2_000_000_000,
                            start_time_unix_nano: 0,
                            attributes: vec![],
                            exemplars: vec![],
                            flags: 0,
                        }],
                        aggregation_temporality: AggregationTemporality::Cumulative as i32,
                        is_monotonic: true,
                    })),
                    metadata: vec![],
                }],
                schema_url: String::new(),
            }],
            schema_url: String::new(),
        }],
    };

    let result = flatten_metrics_request(&req);
    assert_eq!(result.len(), 1);

    let map = &result[0];
    assert_eq!(map.get("metric.type"), Some(&JsonValue::String("sum".to_string())));
    assert_eq!(
        map.get("metric.aggregation_temporality"),
        Some(&JsonValue::String("cumulative".to_string()))
    );
    assert_eq!(map.get("metric.is_monotonic"), Some(&JsonValue::Bool(true)));
}

#[test]
fn test_flatten_metrics_request_data_point_no_value_skipped() {
    // A data point with no value should be skipped (flatten_number_data_point returns empty map)
    let req = ExportMetricsServiceRequest {
        resource_metrics: vec![ResourceMetrics {
            resource: None,
            scope_metrics: vec![ScopeMetrics {
                scope: None,
                metrics: vec![Metric {
                    name: "empty.gauge".to_string(),
                    description: String::new(),
                    unit: String::new(),
                    data: Some(Data::Gauge(Gauge {
                        data_points: vec![NumberDataPoint {
                            value: None, // no value → skipped
                            time_unix_nano: 0,
                            start_time_unix_nano: 0,
                            attributes: vec![],
                            exemplars: vec![],
                            flags: 0,
                        }],
                    })),
                    metadata: vec![],
                }],
                schema_url: String::new(),
            }],
            schema_url: String::new(),
        }],
    };

    let result = flatten_metrics_request(&req);
    assert!(result.is_empty(), "data points with no value should be skipped");
}
