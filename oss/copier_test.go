package oss

import (
	"context"
	"fmt"
	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss/credentials"
	"github.com/stretchr/testify/assert"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestCopierClientCopierOptions(t *testing.T) {

	cfg := LoadDefaultConfig().
		WithCredentialsProvider(credentials.NewAnonymousCredentialsProvider()).
		WithRegion("cn-hangzhou")

	client := NewClient(cfg)

	// Default
	c := NewCopier(client)
	assert.Equal(t, DefaultCopyParallel, c.options.ParallelNum)
	assert.Equal(t, DefaultCopyPartSize, c.options.PartSize)
	assert.Equal(t, DefaultCopyThreshold, c.options.MultipartCopyThreshold)
	assert.Equal(t, false, c.options.LeavePartsOnError)
	assert.Equal(t, false, c.options.DisableShallowCopy)
	assert.Equal(t, 0, len(c.options.ClientOptions))
	assert.Nil(t, c.options.MetadataProperties)
	assert.Nil(t, c.options.TagProperties)

	// Set From Client
	c = NewCopier(client, func(co *CopierOptions) {
		co.ParallelNum = 2
		co.PartSize = 1024 * 1024
		co.MultipartCopyThreshold = 5 * 1024 * 1024
		co.LeavePartsOnError = true
		co.DisableShallowCopy = true
		co.ClientOptions = []func(do *Options){func(do *Options) {}}
		co.MetadataProperties = &HeadObjectResult{}
		co.TagProperties = &GetObjectTaggingResult{}
	})
	assert.Equal(t, int(2), c.options.ParallelNum)
	assert.Equal(t, int64(1024*1024), c.options.PartSize)
	assert.Equal(t, int64(5*1024*1024), c.options.MultipartCopyThreshold)
	assert.Equal(t, true, c.options.LeavePartsOnError)
	assert.Equal(t, true, c.options.DisableShallowCopy)
	assert.Equal(t, 1, len(c.options.ClientOptions))
	// only supports setting from c.Copy
	assert.Nil(t, c.options.MetadataProperties)
	assert.Nil(t, c.options.TagProperties)

	// Use WithXXX
	c = NewCopier(client, func(co *CopierOptions) {
		co.ParallelNum = 2
		co.PartSize = 1024 * 1024
		co.MultipartCopyThreshold = 5 * 1024 * 1024
		co.LeavePartsOnError = true
		co.DisableShallowCopy = true
		co.ClientOptions = []func(do *Options){func(do *Options) {}}
		co.MetadataProperties = &HeadObjectResult{}
		co.TagProperties = &GetObjectTaggingResult{}
	},
		WithCopierParallelNum(5), WithCopierPartSize(2*1024*1024))
	assert.Equal(t, int(5), c.options.ParallelNum)
	assert.Equal(t, int64(2*1024*1024), c.options.PartSize)
	assert.Equal(t, int64(5*1024*1024), c.options.MultipartCopyThreshold)
	assert.Equal(t, true, c.options.LeavePartsOnError)
	assert.Equal(t, true, c.options.DisableShallowCopy)
	assert.Equal(t, 1, len(c.options.ClientOptions))
	// only supports setting from c.Copy
	assert.Nil(t, c.options.MetadataProperties)
	assert.Nil(t, c.options.TagProperties)

}

func TestCopierApiCopierOptions(t *testing.T) {

	cfg := LoadDefaultConfig().
		WithCredentialsProvider(credentials.NewAnonymousCredentialsProvider()).
		WithRegion("cn-hangzhou")

	client := NewClient(cfg)

	// Default
	c := NewCopier(client)
	assert.Equal(t, DefaultCopyParallel, c.options.ParallelNum)
	assert.Equal(t, DefaultCopyPartSize, c.options.PartSize)
	assert.Equal(t, DefaultCopyThreshold, c.options.MultipartCopyThreshold)
	assert.Equal(t, false, c.options.LeavePartsOnError)
	assert.Equal(t, false, c.options.DisableShallowCopy)
	assert.Equal(t, 0, len(c.options.ClientOptions))
	assert.Nil(t, c.options.MetadataProperties)
	assert.Nil(t, c.options.TagProperties)

	// Set From Client
	deleget, err := c.newDelegate(context.TODO(), &CopyObjectRequest{
		Bucket:       Ptr("bucket"),
		Key:          Ptr("key"),
		SourceBucket: Ptr("src-bucket"),
		SourceKey:    Ptr("src-key"),
	}, func(co *CopierOptions) {
		co.ParallelNum = 2
		co.PartSize = 1024 * 1024
		co.MultipartCopyThreshold = 5 * 1024 * 1024
		co.LeavePartsOnError = true
		co.DisableShallowCopy = true
		co.ClientOptions = []func(do *Options){func(do *Options) {}}
		co.MetadataProperties = &HeadObjectResult{}
		co.TagProperties = &GetObjectTaggingResult{}
	})
	assert.NoError(t, err)

	assert.Equal(t, int(2), deleget.options.ParallelNum)
	assert.Equal(t, int64(1024*1024), deleget.options.PartSize)
	assert.Equal(t, int64(5*1024*1024), deleget.options.MultipartCopyThreshold)
	assert.Equal(t, true, deleget.options.LeavePartsOnError)
	assert.Equal(t, true, deleget.options.DisableShallowCopy)
	assert.Equal(t, 1, len(deleget.options.ClientOptions))
	// only supports setting from c.Copy
	assert.NotNil(t, deleget.options.MetadataProperties)
	assert.NotNil(t, deleget.options.TagProperties)

	// Use WithXXX
	deleget, err = c.newDelegate(context.TODO(), &CopyObjectRequest{
		Bucket:       Ptr("bucket"),
		Key:          Ptr("key"),
		SourceBucket: Ptr("src-bucket"),
		SourceKey:    Ptr("src-key"),
	}, func(co *CopierOptions) {
		co.ParallelNum = 2
		co.PartSize = 1024 * 1024
		co.MultipartCopyThreshold = 5 * 1024 * 1024
		co.LeavePartsOnError = true
		co.DisableShallowCopy = false
		co.ClientOptions = []func(do *Options){func(do *Options) {}, func(do *Options) {}}
		co.MetadataProperties = nil
		co.TagProperties = &GetObjectTaggingResult{}
	},
		WithCopierParallelNum(5),
		WithCopierPartSize(2*1024*1024),
	)

	assert.NoError(t, err)
	assert.Equal(t, int(5), deleget.options.ParallelNum)
	assert.Equal(t, int64(2*1024*1024), deleget.options.PartSize)
	assert.Equal(t, int64(5*1024*1024), deleget.options.MultipartCopyThreshold)
	assert.Equal(t, true, deleget.options.LeavePartsOnError)
	assert.Equal(t, false, deleget.options.DisableShallowCopy)
	assert.Equal(t, 2, len(deleget.options.ClientOptions))
	assert.Nil(t, deleget.options.MetadataProperties)
	assert.NotNil(t, deleget.options.TagProperties)

}

func TestCopierShallowCopyFlags(t *testing.T) {

	cfg := LoadDefaultConfig().
		WithCredentialsProvider(credentials.NewAnonymousCredentialsProvider()).
		WithRegion("cn-hangzhou")

	client := NewClient(cfg)

	// Default
	c := NewCopier(client)
	assert.Equal(t, DefaultCopyParallel, c.options.ParallelNum)
	assert.Equal(t, DefaultCopyPartSize, c.options.PartSize)
	assert.Equal(t, DefaultCopyThreshold, c.options.MultipartCopyThreshold)
	assert.Equal(t, false, c.options.LeavePartsOnError)
	assert.Equal(t, false, c.options.DisableShallowCopy)
	assert.Equal(t, false, c.options.NoCheckSSE)
	assert.Equal(t, false, c.options.NoCheckCrossBucket)
	assert.Equal(t, 0, len(c.options.ClientOptions))
	assert.Nil(t, c.options.MetadataProperties)
	assert.Nil(t, c.options.TagProperties)

	// Set From Client
	deleget, err := c.newDelegate(context.TODO(), &CopyObjectRequest{
		Bucket:       Ptr("bucket"),
		Key:          Ptr("key"),
		SourceBucket: Ptr("src-bucket"),
		SourceKey:    Ptr("src-key"),
	}, func(co *CopierOptions) {
		co.ParallelNum = 2
		co.PartSize = 1024 * 1024
		co.MultipartCopyThreshold = 5 * 1024 * 1024
		co.LeavePartsOnError = true
		co.DisableShallowCopy = true
		co.ClientOptions = []func(do *Options){func(do *Options) {}}
		co.MetadataProperties = &HeadObjectResult{}
		co.TagProperties = &GetObjectTaggingResult{}
		co.NoCheckSSE = true
		co.NoCheckCrossBucket = true
	})
	assert.NoError(t, err)

	assert.Equal(t, int(2), deleget.options.ParallelNum)
	assert.Equal(t, int64(1024*1024), deleget.options.PartSize)
	assert.Equal(t, int64(5*1024*1024), deleget.options.MultipartCopyThreshold)
	assert.Equal(t, true, deleget.options.LeavePartsOnError)
	assert.Equal(t, true, deleget.options.DisableShallowCopy)
	assert.Equal(t, 1, len(deleget.options.ClientOptions))
	// only supports setting from c.Copy
	assert.NotNil(t, deleget.options.MetadataProperties)
	assert.NotNil(t, deleget.options.TagProperties)

	assert.Equal(t, true, deleget.options.NoCheckSSE)
	assert.Equal(t, true, deleget.options.NoCheckCrossBucket)

	// Use WithXXX
	deleget, err = c.newDelegate(context.TODO(), &CopyObjectRequest{
		Bucket:       Ptr("bucket"),
		Key:          Ptr("key"),
		SourceBucket: Ptr("src-bucket"),
		SourceKey:    Ptr("src-key"),
	}, func(co *CopierOptions) {
		co.ParallelNum = 2
		co.PartSize = 1024 * 1024
		co.MultipartCopyThreshold = 5 * 1024 * 1024
		co.LeavePartsOnError = true
		co.DisableShallowCopy = false
		co.ClientOptions = []func(do *Options){func(do *Options) {}, func(do *Options) {}}
		co.MetadataProperties = nil
		co.TagProperties = &GetObjectTaggingResult{}
	},
		WithCopierParallelNum(5),
		WithCopierPartSize(2*1024*1024),
		WithCopierNoCheckCrossBucket(true),
		WithCopierNoCheckSSE(true),
	)

	assert.NoError(t, err)
	assert.Equal(t, int(5), deleget.options.ParallelNum)
	assert.Equal(t, int64(2*1024*1024), deleget.options.PartSize)
	assert.Equal(t, int64(5*1024*1024), deleget.options.MultipartCopyThreshold)
	assert.Equal(t, true, deleget.options.LeavePartsOnError)
	assert.Equal(t, false, deleget.options.DisableShallowCopy)
	assert.Equal(t, 2, len(deleget.options.ClientOptions))
	assert.Nil(t, deleget.options.MetadataProperties)
	assert.NotNil(t, deleget.options.TagProperties)

	assert.Equal(t, true, deleget.options.NoCheckSSE)
	assert.Equal(t, true, deleget.options.NoCheckCrossBucket)
}

func TestCopierShallowCopyFallbackOnEntityTooLarge(t *testing.T) {
	var requestCount int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count := atomic.AddInt32(&requestCount, 1)
		method := r.Method
		path := r.URL.Path
		query := r.URL.RawQuery

		switch {
		// Head source object
		case method == "HEAD" && path == "/bucket/src-key":
			w.Header().Set("Content-Length", fmt.Sprintf("%d", 2*1024*1024))
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("ETag", "\"src-etag\"")
			w.WriteHeader(200)

		// CopyObject returns EntityTooLarge
		case method == "PUT" && path == "/bucket/dst-key" && query == "":
			w.Header().Set("Content-Type", "application/xml")
			w.Header().Set("x-oss-request-id", "req-copy-fail")
			w.WriteHeader(400)
			w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<Error>
  <Code>EntityTooLarge</Code>
  <Message>Entity Too Large</Message>
  <RequestId>req-copy-fail</RequestId>
</Error>`))

		// InitiateMultipartUpload
		case method == "POST" && path == "/bucket/dst-key" && strings.Contains(query, "uploads"):
			w.Header().Set("Content-Type", "application/xml")
			w.Header().Set("x-oss-request-id", "req-init")
			w.WriteHeader(200)
			w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<InitiateMultipartUploadResult>
  <Bucket>bucket</Bucket>
  <Key>dst-key</Key>
  <UploadId>upload-id-123</UploadId>
</InitiateMultipartUploadResult>`))

		// UploadPartCopy
		case method == "PUT" && path == "/bucket/dst-key" && strings.Contains(query, "partNumber="):
			w.Header().Set("Content-Type", "application/xml")
			w.Header().Set("x-oss-request-id", "req-part-copy")
			w.WriteHeader(200)
			w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<CopyPartResult>
  <LastModified>2024-01-01T00:00:00.000Z</LastModified>
  <ETag>"part-etag"</ETag>
</CopyPartResult>`))

		// CompleteMultipartUpload
		case method == "POST" && path == "/bucket/dst-key":
			w.Header().Set("Content-Type", "application/xml")
			w.Header().Set("x-oss-request-id", "req-complete")
			w.WriteHeader(200)
			w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<CompleteMultipartUploadResult>
  <Location>http://bucket.oss-cn-hangzhou.aliyuncs.com/dst-key</Location>
  <Bucket>bucket</Bucket>
  <Key>dst-key</Key>
  <ETag>"final-etag"</ETag>
</CompleteMultipartUploadResult>`))
		default:
			t.Fatalf("unexpected request #%d: %s %s?%s", count, method, path, query)
		}
		t.Logf("request #%d: %s %s?%s", count, method, path, query)
	}))
	defer server.Close()

	cfg := LoadDefaultConfig().
		WithCredentialsProvider(credentials.NewAnonymousCredentialsProvider()).
		WithRegion("cn-hangzhou").
		WithEndpoint(server.URL)

	client := NewClient(cfg)
	copier := NewCopier(client, func(co *CopierOptions) {
		co.MultipartCopyThreshold = 1024 * 1024
		co.PartSize = 1024 * 1024
		co.ParallelNum = 1
	})

	result, err := copier.Copy(context.TODO(), &CopyObjectRequest{
		Bucket:    Ptr("bucket"),
		Key:       Ptr("dst-key"),
		SourceKey: Ptr("src-key"),
	})

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "upload-id-123", *result.UploadId)
	assert.Equal(t, "\"final-etag\"", *result.ETag)
	assert.Equal(t, int32(6), atomic.LoadInt32(&requestCount))
}

func TestCopierMultipartCopyForwardsConditionsAndTrafficLimit(t *testing.T) {
	const (
		partSize          = 1024 * 1024
		ifMatch           = `"src-etag"`
		ifNoneMatch       = `"other-etag"`
		ifModifiedSince   = "Mon, 01 Jan 2024 00:00:00 GMT"
		ifUnmodifiedSince = "Tue, 02 Jan 2024 00:00:00 GMT"
		trafficLimit      = 819200
	)
	headers := map[string]string{
		"x-oss-copy-source-if-match":            ifMatch,
		"x-oss-copy-source-if-none-match":       ifNoneMatch,
		"x-oss-copy-source-if-modified-since":   ifModifiedSince,
		"x-oss-copy-source-if-unmodified-since": ifUnmodifiedSince,
		"x-oss-traffic-limit":                   fmt.Sprint(trafficLimit),
	}
	for _, tc := range []struct {
		name        string
		withOptions bool
	}{
		{name: "explicit options", withOptions: true},
		{name: "omitted options"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var partCount int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				query := r.URL.Query()
				w.Header().Set("Content-Type", "application/xml")
				switch {
				case r.Method == http.MethodPost && r.URL.Path == "/bucket/dst-key" && query.Has("uploads"):
					fmt.Fprint(w, `<InitiateMultipartUploadResult><UploadId>upload-id-123</UploadId></InitiateMultipartUploadResult>`)
				case r.Method == http.MethodPut && r.URL.Path == "/bucket/dst-key" && query.Has("partNumber"):
					part := atomic.AddInt32(&partCount, 1)
					assert.Equal(t, fmt.Sprint(part), query.Get("partNumber"))
					for header, value := range headers {
						if tc.withOptions {
							assert.Equal(t, value, r.Header.Get(header), "part %d header %s", part, header)
						} else {
							assert.NotContains(t, r.Header, http.CanonicalHeaderKey(header), "part %d", part)
						}
					}
					fmt.Fprint(w, `<CopyPartResult><ETag>"part-etag"</ETag></CopyPartResult>`)
				case r.Method == http.MethodPost && r.URL.Path == "/bucket/dst-key" && query.Get("uploadId") == "upload-id-123":
					fmt.Fprint(w, `<CompleteMultipartUploadResult><ETag>"final-etag"</ETag></CompleteMultipartUploadResult>`)
				default:
					t.Errorf("unexpected request: %s %s", r.Method, r.URL)
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			defer server.Close()

			client := NewClient(LoadDefaultConfig().
				WithCredentialsProvider(credentials.NewAnonymousCredentialsProvider()).
				WithRegion("cn-hangzhou").
				WithEndpoint(server.URL))
			copier := client.NewCopier(func(o *CopierOptions) {
				o.MultipartCopyThreshold = partSize
				o.PartSize = partSize
				o.ParallelNum = 1
				o.DisableShallowCopy = true
			})
			request := &CopyObjectRequest{
				Bucket:    Ptr("bucket"),
				Key:       Ptr("dst-key"),
				SourceKey: Ptr("src-key"),
			}
			if tc.withOptions {
				request.IfMatch = Ptr(ifMatch)
				request.IfNoneMatch = Ptr(ifNoneMatch)
				request.IfModifiedSince = Ptr(ifModifiedSince)
				request.IfUnmodifiedSince = Ptr(ifUnmodifiedSince)
				request.TrafficLimit = trafficLimit
			}
			result, err := copier.Copy(context.Background(), request, func(o *CopierOptions) {
				o.MetadataProperties = &HeadObjectResult{ContentLength: 2 * partSize}
			})

			assert.NoError(t, err)
			if assert.NotNil(t, result) {
				assert.Equal(t, "upload-id-123", ToString(result.UploadId))
				assert.Equal(t, `"final-etag"`, ToString(result.ETag))
			}
			assert.Equal(t, int32(2), atomic.LoadInt32(&partCount))
		})
	}
}

func TestCopierPinSource(t *testing.T) {
	const (
		partSize      = 1024 * 1024
		sourceETag    = `"source-etag"`
		explicitETag  = `"caller-etag"`
		sourceVersion = "source-version"
		callerVersion = "caller-version"
	)
	for _, tc := range []struct {
		name                                  string
		pin, small, shallow, withTags         bool
		fallback, sourceMoves                 bool
		metadata                              *HeadObjectResult
		ifMatch, ifNoneMatch                  *string
		headVersion, explicitVersion          string
		wantPartIfMatch, wantVersion, wantErr string
		wantCalls                             [5]int32 // CopyObject, Initiate, UploadPartCopy, Complete, Abort
	}{
		{name: "default off", headVersion: sourceVersion, withTags: true, wantCalls: [5]int32{0, 1, 2, 1, 0}},
		{name: "pin both ETag and version", pin: true, headVersion: sourceVersion, withTags: true, wantPartIfMatch: sourceETag, wantVersion: sourceVersion, wantCalls: [5]int32{0, 1, 2, 1, 0}},
		{name: "no version pins only ETag", pin: true, wantPartIfMatch: sourceETag, wantCalls: [5]int32{0, 1, 2, 1, 0}},
		{name: "null version is forwarded", pin: true, headVersion: "null", wantPartIfMatch: sourceETag, wantVersion: "null", wantCalls: [5]int32{0, 1, 2, 1, 0}},
		{name: "source changes", pin: true, sourceMoves: true, wantPartIfMatch: sourceETag, wantErr: "PreconditionFailed", wantCalls: [5]int32{0, 1, 2, 0, 1}},
		{name: "explicit IfMatch with pinned version", pin: true, headVersion: sourceVersion, ifMatch: Ptr(explicitETag), wantPartIfMatch: explicitETag, wantVersion: sourceVersion, wantCalls: [5]int32{0, 1, 2, 1, 0}},
		{name: "explicit version with pinned ETag", pin: true, metadata: &HeadObjectResult{ContentLength: 2 * partSize, ETag: Ptr(sourceETag), VersionId: Ptr(sourceVersion)}, explicitVersion: callerVersion, wantPartIfMatch: sourceETag, wantVersion: callerVersion, wantCalls: [5]int32{0, 1, 2, 1, 0}},
		{name: "explicit null version with pinning off", headVersion: "null", explicitVersion: "null", withTags: true, wantVersion: "null", wantCalls: [5]int32{0, 1, 2, 1, 0}},
		{name: "no ETag pins only version", pin: true, metadata: &HeadObjectResult{ContentLength: 2 * partSize, VersionId: Ptr(sourceVersion)}, wantVersion: sourceVersion, wantCalls: [5]int32{0, 1, 2, 1, 0}},
		{name: "preserve another caller condition", pin: true, ifNoneMatch: Ptr(`"other-etag"`), wantPartIfMatch: sourceETag, wantCalls: [5]int32{0, 1, 2, 1, 0}},
		{name: "small copy unchanged", pin: true, small: true, headVersion: sourceVersion, wantCalls: [5]int32{1, 0, 0, 0, 0}},
		{name: "shallow copy unchanged", pin: true, shallow: true, headVersion: sourceVersion, wantCalls: [5]int32{1, 0, 0, 0, 0}},
		{name: "pin only after shallow fallback", pin: true, fallback: true, headVersion: sourceVersion, wantPartIfMatch: sourceETag, wantVersion: sourceVersion, wantCalls: [5]int32{1, 1, 2, 1, 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const sourcePath = "/bucket/src-key"
			var calls [5]int32
			var tagCalls int32
			wantCopySource := sourcePath
			if tc.wantVersion != "" {
				wantCopySource += "?versionId=" + tc.wantVersion
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				query := r.URL.Query()
				w.Header().Set("Content-Type", "application/xml")
				switch {
				case r.Method == http.MethodHead && r.URL.Path == sourcePath:
					assert.Nil(t, tc.metadata, "supplied metadata should skip HEAD")
					assert.Equal(t, tc.explicitVersion, query.Get("versionId"))
					size := 2 * partSize
					if tc.small {
						size = partSize
					}
					w.Header().Set("Content-Length", fmt.Sprint(size))
					w.Header().Set("ETag", sourceETag)
					if tc.headVersion != "" {
						w.Header().Set("x-oss-version-id", tc.headVersion)
					}
					if tc.withTags {
						w.Header().Set("x-oss-tagging-count", "1")
					}
				case r.Method == http.MethodGet && r.URL.Path == sourcePath && query.Has("tagging"):
					atomic.AddInt32(&tagCalls, 1)
					assert.Equal(t, tc.wantVersion, query.Get("versionId"))
					fmt.Fprint(w, `<Tagging><TagSet><Tag><Key>key</Key><Value>value</Value></Tag></TagSet></Tagging>`)
				case r.Method == http.MethodPut && query.Has("partNumber"):
					part := atomic.AddInt32(&calls[2], 1)
					assert.Equal(t, wantCopySource, r.Header.Get("x-oss-copy-source"))
					assert.Equal(t, tc.wantPartIfMatch, r.Header.Get("x-oss-copy-source-if-match"))
					assert.Equal(t, ToString(tc.ifNoneMatch), r.Header.Get("x-oss-copy-source-if-none-match"))
					if tc.sourceMoves && part == 2 && r.Header.Get("x-oss-copy-source-if-match") == sourceETag {
						w.WriteHeader(http.StatusPreconditionFailed)
						fmt.Fprint(w, `<Error><Code>PreconditionFailed</Code><Message>source changed</Message></Error>`)
						return
					}
					fmt.Fprint(w, `<CopyPartResult><ETag>"part-etag"</ETag></CopyPartResult>`)
				case r.Method == http.MethodPut:
					atomic.AddInt32(&calls[0], 1)
					assert.Equal(t, sourcePath, r.Header.Get("x-oss-copy-source"))
					assert.Empty(t, r.Header.Get("x-oss-copy-source-if-match"))
					if tc.fallback {
						w.WriteHeader(http.StatusBadRequest)
						fmt.Fprint(w, `<Error><Code>EntityTooLarge</Code></Error>`)
						return
					}
					fmt.Fprint(w, `<CopyObjectResult><ETag>"copy-etag"</ETag></CopyObjectResult>`)
				case r.Method == http.MethodPost && query.Has("uploads"):
					atomic.AddInt32(&calls[1], 1)
					if tc.withTags {
						assert.Equal(t, "key=value", r.Header.Get("x-oss-tagging"))
					}
					fmt.Fprint(w, `<InitiateMultipartUploadResult><UploadId>upload-1</UploadId></InitiateMultipartUploadResult>`)
				case r.Method == http.MethodPost && query.Has("uploadId"):
					atomic.AddInt32(&calls[3], 1)
					fmt.Fprint(w, `<CompleteMultipartUploadResult><ETag>"complete-etag"</ETag></CompleteMultipartUploadResult>`)
				case r.Method == http.MethodDelete && query.Has("uploadId"):
					atomic.AddInt32(&calls[4], 1)
					w.WriteHeader(http.StatusNoContent)
				default:
					t.Errorf("unexpected request: %s %s", r.Method, r.URL)
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			defer server.Close()

			client := NewClient(LoadDefaultConfig().
				WithCredentialsProvider(credentials.NewAnonymousCredentialsProvider()).
				WithRegion("cn-hangzhou").
				WithEndpoint(server.URL))
			copier := client.NewCopier(func(o *CopierOptions) {
				o.MultipartCopyThreshold = partSize
				o.PartSize = partSize
				o.ParallelNum = 1
				o.DisableShallowCopy = !tc.shallow && !tc.fallback
			})
			opts := []func(*CopierOptions){func(o *CopierOptions) { o.MetadataProperties = tc.metadata }}
			if tc.pin {
				opts = append(opts, WithPinSource(true))
			}
			request := &CopyObjectRequest{
				Bucket:      Ptr("bucket"),
				Key:         Ptr("dst-key"),
				SourceKey:   Ptr("src-key"),
				IfMatch:     tc.ifMatch,
				IfNoneMatch: tc.ifNoneMatch,
			}
			if tc.explicitVersion != "" {
				request.SourceVersionId = Ptr(tc.explicitVersion)
			}
			originalSourceVersion := request.SourceVersionId
			result, err := copier.Copy(context.Background(), request, opts...)
			if tc.wantErr == "" {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			} else {
				assert.ErrorContains(t, err, tc.wantErr)
				assert.Nil(t, result)
			}
			for i, want := range tc.wantCalls {
				assert.Equal(t, want, atomic.LoadInt32(&calls[i]), "operation %d", i)
			}
			var wantTagCalls int32
			if tc.withTags {
				wantTagCalls = 1
			}
			assert.Equal(t, wantTagCalls, atomic.LoadInt32(&tagCalls), "GetObjectTagging calls")
			assert.Equal(t, tc.ifMatch, request.IfMatch, "the caller's request must not be modified")
			assert.Equal(t, originalSourceVersion, request.SourceVersionId, "the caller's request must not be modified")
		})
	}
}

func TestCopierShallowCopyFallbackMultiCopyFails(t *testing.T) {
	var requestCount int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count := atomic.AddInt32(&requestCount, 1)
		method := r.Method
		path := r.URL.Path
		query := r.URL.RawQuery

		switch {
		// Head source object
		case method == "HEAD" && path == "/bucket/src-key":
			w.Header().Set("Content-Length", fmt.Sprintf("%d", 2*1024*1024))
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("ETag", "\"src-etag\"")
			w.WriteHeader(200)

		// CopyObject returns EntityTooLarge -> triggers fallback
		case method == "PUT" && path == "/bucket/dst-key" && query == "":
			w.Header().Set("Content-Type", "application/xml")
			w.Header().Set("x-oss-request-id", "req-copy-fail")
			w.WriteHeader(400)
			w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<Error>
  <Code>EntityTooLarge</Code>
  <Message>Entity Too Large</Message>
  <RequestId>req-copy-fail</RequestId>
</Error>`))

		// InitiateMultipartUpload fails (non-retriable), so multiCopy fails
		case method == "POST" && path == "/bucket/dst-key" && strings.Contains(query, "uploads"):
			w.Header().Set("Content-Type", "application/xml")
			w.Header().Set("x-oss-request-id", "req-init-fail")
			w.WriteHeader(403)
			w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<Error>
  <Code>AccessDenied</Code>
  <Message>Access Denied</Message>
  <RequestId>req-init-fail</RequestId>
</Error>`))
		default:
			t.Fatalf("unexpected request #%d: %s %s?%s", count, method, path, query)
		}
		t.Logf("request #%d: %s %s?%s", count, method, path, query)
	}))
	defer server.Close()

	cfg := LoadDefaultConfig().
		WithCredentialsProvider(credentials.NewAnonymousCredentialsProvider()).
		WithRegion("cn-hangzhou").
		WithEndpoint(server.URL).
		WithRetryMaxAttempts(1)

	client := NewClient(cfg)
	copier := NewCopier(client, func(co *CopierOptions) {
		co.MultipartCopyThreshold = 1024 * 1024
		co.PartSize = 1024 * 1024
		co.ParallelNum = 1
	})

	result, err := copier.Copy(context.TODO(), &CopyObjectRequest{
		Bucket:    Ptr("bucket"),
		Key:       Ptr("dst-key"),
		SourceKey: Ptr("src-key"),
	})

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "AccessDenied")
	// HEAD + CopyObject(EntityTooLarge) + InitiateMultipartUpload(AccessDenied)
	assert.Equal(t, int32(3), atomic.LoadInt32(&requestCount))
}

func TestCopierShallowCopyNoFallbackOnOtherError(t *testing.T) {
	var requestCount int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count := atomic.AddInt32(&requestCount, 1)
		method := r.Method
		path := r.URL.Path
		query := r.URL.RawQuery

		switch {
		// Head source object
		case method == "HEAD" && path == "/bucket/src-key":
			w.Header().Set("Content-Length", fmt.Sprintf("%d", 2*1024*1024))
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("ETag", "\"src-etag\"")
			w.WriteHeader(200)

		// CopyObject returns a non-EntityTooLarge error -> must NOT fall back
		case method == "PUT" && path == "/bucket/dst-key" && query == "":
			w.Header().Set("Content-Type", "application/xml")
			w.Header().Set("x-oss-request-id", "req-copy-denied")
			w.WriteHeader(403)
			w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<Error>
  <Code>AccessDenied</Code>
  <Message>Access Denied</Message>
  <RequestId>req-copy-denied</RequestId>
</Error>`))
		default:
			t.Fatalf("unexpected request #%d: %s %s?%s (fallback should not happen)", count, method, path, query)
		}
		t.Logf("request #%d: %s %s?%s", count, method, path, query)
	}))
	defer server.Close()

	cfg := LoadDefaultConfig().
		WithCredentialsProvider(credentials.NewAnonymousCredentialsProvider()).
		WithRegion("cn-hangzhou").
		WithEndpoint(server.URL).
		WithRetryMaxAttempts(1)

	client := NewClient(cfg)
	copier := NewCopier(client, func(co *CopierOptions) {
		co.MultipartCopyThreshold = 1024 * 1024
		co.PartSize = 1024 * 1024
		co.ParallelNum = 1
	})

	result, err := copier.Copy(context.TODO(), &CopyObjectRequest{
		Bucket:    Ptr("bucket"),
		Key:       Ptr("dst-key"),
		SourceKey: Ptr("src-key"),
	})

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "AccessDenied")
	// Only HEAD + CopyObject; no InitiateMultipartUpload means no fallback happened
	assert.Equal(t, int32(2), atomic.LoadInt32(&requestCount))
}

func TestCopierMultipartCopyTaggingUrlEncoded(t *testing.T) {
	var requestCount int32
	var taggingHeader string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count := atomic.AddInt32(&requestCount, 1)
		method := r.Method
		path := r.URL.Path
		query := r.URL.RawQuery

		switch {
		// Head source object
		case method == "HEAD" && path == "/bucket/src-key":
			w.Header().Set("Content-Length", fmt.Sprintf("%d", 2*1024*1024))
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("ETag", "\"src-etag\"")
			w.Header().Set("x-oss-tagging-count", "2")
			w.WriteHeader(200)

		// GetObjectTagging returns tags with special characters
		case method == "GET" && path == "/bucket/src-key" && strings.Contains(query, "tagging"):
			w.Header().Set("Content-Type", "application/xml")
			w.Header().Set("x-oss-request-id", "req-tag")
			w.WriteHeader(200)
			w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<Tagging>
  <TagSet>
    <Tag><Key>a=b</Key><Value>c+d</Value></Tag>
    <Tag><Key>key with space</Key><Value>value+with=special</Value></Tag>
  </TagSet>
</Tagging>`))

		// InitiateMultipartUpload
		case method == "POST" && path == "/bucket/dst-key" && strings.Contains(query, "uploads"):
			taggingHeader = r.Header.Get("x-oss-tagging")
			w.Header().Set("Content-Type", "application/xml")
			w.Header().Set("x-oss-request-id", "req-init")
			w.WriteHeader(200)
			w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<InitiateMultipartUploadResult>
  <Bucket>bucket</Bucket>
  <Key>dst-key</Key>
  <UploadId>upload-id-123</UploadId>
</InitiateMultipartUploadResult>`))

		// UploadPartCopy
		case method == "PUT" && path == "/bucket/dst-key" && strings.Contains(query, "partNumber="):
			w.Header().Set("Content-Type", "application/xml")
			w.Header().Set("x-oss-request-id", "req-part-copy")
			w.WriteHeader(200)
			w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<CopyPartResult>
  <LastModified>2024-01-01T00:00:00.000Z</LastModified>
  <ETag>"part-etag"</ETag>
</CopyPartResult>`))

		// CompleteMultipartUpload
		case method == "POST" && path == "/bucket/dst-key":
			w.Header().Set("Content-Type", "application/xml")
			w.Header().Set("x-oss-request-id", "req-complete")
			w.WriteHeader(200)
			w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<CompleteMultipartUploadResult>
  <Location>http://bucket.oss-cn-hangzhou.aliyuncs.com/dst-key</Location>
  <Bucket>bucket</Bucket>
  <Key>dst-key</Key>
  <ETag>"final-etag"</ETag>
</CompleteMultipartUploadResult>`))
		default:
			t.Fatalf("unexpected request #%d: %s %s?%s", count, method, path, query)
		}
		t.Logf("request #%d: %s %s?%s", count, method, path, query)
	}))
	defer server.Close()

	cfg := LoadDefaultConfig().
		WithCredentialsProvider(credentials.NewAnonymousCredentialsProvider()).
		WithRegion("cn-hangzhou").
		WithEndpoint(server.URL)

	client := NewClient(cfg)
	copier := NewCopier(client, func(co *CopierOptions) {
		co.MultipartCopyThreshold = 1024 * 1024
		co.PartSize = 1024 * 1024
		co.ParallelNum = 1
		co.DisableShallowCopy = true
	})

	result, err := copier.Copy(context.TODO(), &CopyObjectRequest{
		Bucket:    Ptr("bucket"),
		Key:       Ptr("dst-key"),
		SourceKey: Ptr("src-key"),
	})

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "a%3Db=c%2Bd&key%20with%20space=value%2Bwith%3Dspecial", taggingHeader)
}
