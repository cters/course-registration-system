/**
 * DMN Fetch Debug Helper - Diagnostic Test Suite
 * 
 * Copy the functions below and paste into browser console
 * Then run: testDMNFetch() or testDMNFetchFull()
 */

/**
 * Quick Test - Just check if fetch works
 */
async function testDMNFetch() {
  console.clear();
  console.log('%c🧪 DMN Fetch - Quick Test', 'font-size: 18px; font-weight: bold; color: #0066cc;');
  console.log('%c═══════════════════════════════════════════════════════', 'color: #0066cc;');
  
  const modelId = 'decision-service-model-1'; // Change this!
  const baseUrl = 'http://localhost:8080';
  const auth = btoa('rest-admin:test');
  const url = `${baseUrl}/repository/models/${modelId}/source`;
  
  console.log('\\n📋 Test Parameters:');
  console.log('   Model ID:', modelId);
  console.log('   Base URL:', baseUrl);
  console.log('   Full URL:', url);
  
  try {
    console.log('\\n🔄 Fetching...');
    const response = await fetch(url, {
      headers: { 'Authorization': `Basic ${auth}` }
    });
    
    console.log('\\n📊 Response:');
    console.log('   Status:', response.status);
    console.log('   OK:', response.ok);
    console.log('   Status Text:', response.statusText);
    
    if (!response.ok) {
      console.error('\\n❌ Request failed!');
      console.error('   Status Code:', response.status);
      if (response.status === 404) {
        console.error('   → Model not found. Check modelId is correct.');
      } else if (response.status === 401) {
        console.error('   → Authentication failed. Check credentials.');
      } else if (response.status === 403) {
        console.error('   → Permission denied. Check user role.');
      }
      return;
    }
    
    const data = await response.text();
    
    console.log('\\n✅ Success!');
    console.log('   Data length:', data.length, 'bytes');
    console.log('   Is XML:', data.includes('<?xml'));
    console.log('   First 200 chars:', data.substring(0, 200));
    
  } catch (error) {
    console.error('\\n💥 Network Error!');
    const errorMsg = error instanceof Error ? error.message : String(error);
    const errorType = error instanceof Error ? error.name : 'Unknown';
    console.error('   Message:', errorMsg);
    console.error('   Type:', errorType);
    console.error('\\n   Check if API is running: http://localhost:8080/health');
  }
  
  console.log('\\n%c═══════════════════════════════════════════════════════', 'color: #0066cc;');
}

/**
 * Full Test - Complete diagnostic
 */
async function testDMNFetchFull() {
  console.clear();
  console.log('%c🔬 DMN Fetch - Full Diagnostic Test', 'font-size: 18px; font-weight: bold; color: #0066cc;');
  console.log('%c═══════════════════════════════════════════════════════', 'color: #0066cc;');
  
  const modelId = 'decision-service-model-1'; // Change this!
  const baseUrl = 'http://localhost:8080';
  const username = 'rest-admin';
  const password = 'test';
  
  console.log('\\n📋 Configuration:');
  console.log('   Model ID:', modelId);
  console.log('   API URL:', baseUrl);
  console.log('   Username:', username);
  
  // Test 1: API Connectivity
  console.log('\\n%c✅ TEST 1: API Connectivity', 'font-size: 12px; color: #0066cc; font-weight: bold;');
  try {
    const health = await fetch(`${baseUrl}/health`);
    if (health.ok) {
      console.log('   ✅ API is reachable and responding');
    } else {
      console.log('   ⚠️ API responded with status:', health.status);
    }
  } catch (e) {
    console.error('   ❌ Cannot reach API at:', baseUrl);
    const msg = e instanceof Error ? e.message : String(e);
    console.error('   Error:', msg);
    return;
  }
  
  // Test 2: Authentication
  console.log('\\n%c✅ TEST 2: Authentication', 'font-size: 12px; color: #0066cc; font-weight: bold;');
  const auth = btoa(`${username}:${password}`);
  try {
    const list = await fetch(`${baseUrl}/repository/models`, {
      headers: { 'Authorization': `Basic ${auth}` }
    });
    if (list.ok) {
      console.log('   ✅ Authentication successful');
      const models = await list.json();
      console.log('   Found models:', models.size || models.data?.length || 'N/A');
    } else {
      console.log('   ❌ Authentication failed with status:', list.status);
    }
  } catch (e) {
    const msg = e instanceof Error ? e.message : String(e);
    console.error('   ❌ Auth test failed:', msg);
  }
  
  // Test 3: Fetch Specific Model Metadata
  console.log('\\n%c✅ TEST 3: Get Model Metadata', 'font-size: 12px; color: #0066cc; font-weight: bold;');
  try {
    const meta = await fetch(`${baseUrl}/repository/models/${modelId}`, {
      headers: { 'Authorization': `Basic ${auth}` }
    });
    if (meta.ok) {
      const modelData = await meta.json();
      console.log('   ✅ Model metadata found:');
      console.log('      ID:', modelData.id);
      console.log('      Name:', modelData.name);
      console.log('      Type:', modelData.type);
    } else if (meta.status === 404) {
      console.log('   ❌ Model not found (404)');
      console.log('   Check if modelId is correct:', modelId);
    } else {
      console.log('   ❌ Error fetching metadata, status:', meta.status);
    }
  } catch (e) {
    const msg = e instanceof Error ? e.message : String(e);
    console.error('   ❌ Failed:', msg);
  }
  
  // Test 4: Fetch Model Source (DMN XML)
  console.log('\\n%c✅ TEST 4: Fetch Model Source (DMN XML)', 'font-size: 12px; color: #0066cc; font-weight: bold;');
  const sourceUrl = `${baseUrl}/repository/models/${modelId}/source`;
  try {
    const source = await fetch(sourceUrl, {
      headers: { 'Authorization': `Basic ${auth}` }
    });
    
    console.log('   Response Status:', source.status);
    console.log('   Response OK:', source.ok);
    
    if (source.ok) {
      const xml = await source.text();
      console.log('   ✅ Source fetched successfully!');
      console.log('      Length:', xml.length, 'bytes');
      console.log('      Is XML:', xml.includes('<?xml'));
      console.log('      Has <definitions>:', xml.includes('<definitions'));
      
      // Parse XML to check structure
      try {
        const parser = new DOMParser();
        const doc = parser.parseFromString(xml, 'text/xml');
        if (doc.getElementsByTagName('parsererror').length === 0) {
          console.log('      ✅ XML is valid and parseable');
          console.log('      Root element:', doc.documentElement.tagName);
          console.log('      Namespace:', doc.documentElement.getAttribute('xmlns'));
        } else {
          console.log('      ❌ XML parsing error');
        }
      } catch (e) {
        const msg = e instanceof Error ? e.message : String(e);
        console.log('      ⚠️ Could not parse XML:', msg);
      }
      
      // Show preview
      console.log('\\n   📄 XML Preview (first 300 chars):');
      console.log('   ' + xml.substring(0, 300).split('\\n').join('\\n   '));
      
    } else if (source.status === 404) {
      console.log('   ❌ Model source not found (404)');
      console.log('   The model exists but has no source/XML content');
      console.log('   Try creating/saving the model again');
    } else if (source.status === 401) {
      console.log('   ❌ Authentication failed (401)');
      console.log('   Check username and password');
    } else if (source.status === 403) {
      console.log('   ❌ Permission denied (403)');
      console.log('   User does not have access to this model');
    } else {
      console.log('   ❌ Error:', source.status, source.statusText);
    }
    
  } catch (e) {
    const msg = e instanceof Error ? e.message : String(e);
    console.error('   💥 Network error:', msg);
    console.error('   Cannot connect to:', sourceUrl);
  }
  
  // Test 5: Environment Check
  console.log('\\n%c✅ TEST 5: Environment Variables', 'font-size: 12px; color: #0066cc; font-weight: bold;');
  console.log('   NEXT_PUBLIC_API_BASE_URL:', process.env.NEXT_PUBLIC_API_BASE_URL || '(not set)');
  console.log('   NEXT_PUBLIC_API_USERNAME:', process.env.NEXT_PUBLIC_API_USERNAME || '(not set)');
  console.log('   NODE_ENV:', process.env.NODE_ENV || '(not set)');
  
  console.log('\\n%c═══════════════════════════════════════════════════════', 'color: #0066cc;');
  console.log('%c✅ Diagnostic tests complete!', 'font-size: 12px; font-weight: bold;');
}

/**
 * Test Response Handler - Check what the app is doing
 */
function testResponseHandling() {
  console.log('%c🧪 Testing Response Handling', 'font-size: 14px; font-weight: bold;');
  
  const testCases = [
    { status: 200, name: '✅ Success (200)' },
    { status: 404, name: '❌ Not Found (404)' },
    { status: 401, name: '❌ Unauthorized (401)' },
    { status: 403, name: '❌ Forbidden (403)' },
    { status: 500, name: '❌ Server Error (500)' }
  ];
  
  testCases.forEach(test => {
    console.log(`\\n${test.name}:`);
    
    if (test.status === 200) {
      console.log('   → Should show DMN content in editor');
    } else if (test.status === 404) {
      console.log('   → Should show: \"Model source not found\"');
      console.log('   → Should create default empty decision service');
    } else if (test.status === 401) {
      console.log('   → Should show: \"Unauthorized access\"');
      console.log('   → Check API credentials in .env');
    } else if (test.status === 403) {
      console.log('   → Should show: \"Access forbidden\"');
      console.log('   → Check user permissions');
    } else if (test.status === 500) {
      console.log('   → Should show: \"Server error\"');
      console.log('   → Check API server logs');
    }
  });
}

/**
 * Print Instructions
 */
function printDMNDebugHelp() {
  console.clear();
  console.log('%c📚 DMN Fetch Debug - How to Use', 'font-size: 16px; font-weight: bold; color: #0066cc;');
  console.log('%c════════════════════════════════════════════════', 'color: #0066cc;');
  
  console.log('\\n%cAvailable functions:', 'font-size: 12px; font-weight: bold;');
  
  console.log('\\n1️⃣  testDMNFetch()');
  console.log('   Quick test to check if DMN fetch works');
  console.log('   Use this first for basic diagnostics');
  
  console.log('\\n2️⃣  testDMNFetchFull()');
  console.log('   Complete diagnostic test');
  console.log('   Tests: API connectivity, auth, model fetch, source fetch');
  
  console.log('\\n3️⃣  testResponseHandling()');
  console.log('   Shows what to expect for different response codes');
  
  console.log('\\n%cHow to use:', 'font-size: 12px; font-weight: bold;');
  console.log('\\n  // Quick test:');
  console.log('  testDMNFetch()');
  console.log('\\n  // Full diagnostic:');
  console.log('  testDMNFetchFull()');
  console.log('\\n  // Check response handling:');
  console.log('  testResponseHandling()');
  
  console.log('\\n%c💡 Tips:', 'font-size: 12px; font-weight: bold;');
  console.log('  • Change modelId in the function to match your model');
  console.log('  • Make sure API server is running (docker-compose up -d)');
  console.log('  • Check .env.local has correct API_BASE_URL');
  console.log('  • Look at Network tab for actual HTTP requests');
  
  console.log('\\n%c════════════════════════════════════════════════', 'color: #0066cc;');
}

// Print help immediately when loaded
printDMNDebugHelp();
