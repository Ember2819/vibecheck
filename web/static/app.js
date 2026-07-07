document.addEventListener('DOMContentLoaded', function() {
  var form = document.querySelector('.search-form');
  if (form) {
    var submitBtn = form.querySelector('.submit-btn');
    form.addEventListener('submit', function() {
      submitBtn.disabled = true;
      submitBtn.textContent = 'Analyzing...';
    });
  }

  var urlInput = document.querySelector('.url-input');
  if (urlInput) {
    var url = new URL(window.location.href);
    var urlParam = url.searchParams.get('url');
    if (urlParam) {
      urlInput.value = urlParam;
    }
  }

  var getKeyBtn = document.getElementById('getKeyBtn');
  if (getKeyBtn) {
    getKeyBtn.addEventListener('click', function() {
      getKeyBtn.disabled = true;
      getKeyBtn.textContent = 'Generating...';

      fetch('https://vibecheck-api-io.fly.dev/v1/keys', {
        method: 'POST'
      })
      .then(function(r) { return r.json(); })
      .then(function(data) {
        if (data.api_key) {
          document.getElementById('keyDisplay').style.display = 'block';
          document.getElementById('apiKeyValue').textContent = data.api_key;
          document.getElementById('curlExample').textContent =
            'curl -X POST https://vibecheck-api-io.fly.dev/v1/analyze \\\n' +
            '  -H "Authorization: Bearer ' + data.api_key + '" \\\n' +
            '  -H "Content-Type: application/json" \\\n' +
            '  -d \'{"url": "https://example.com"}\'';
          getKeyBtn.textContent = 'Got it!';
          getKeyBtn.style.display = 'none';
        } else {
          getKeyBtn.textContent = 'Try again';
          getKeyBtn.disabled = false;
        }
      })
      .catch(function() {
        getKeyBtn.textContent = 'Error - try again';
        getKeyBtn.disabled = false;
      });
    });
  }
});
