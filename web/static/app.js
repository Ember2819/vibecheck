document.addEventListener('DOMContentLoaded', function() {
  var form = document.querySelector('.search-form');
  if (!form) return;

  var input = form.querySelector('.url-input');
  var submitBtn = form.querySelector('.submit-btn');

  form.addEventListener('submit', function() {
    submitBtn.disabled = true;
    submitBtn.textContent = 'Analyzing...';
  });

  if (input) {
    var url = new URL(window.location.href);
    var urlParam = url.searchParams.get('url');
    if (urlParam) {
      input.value = urlParam;
    }
  }
});
